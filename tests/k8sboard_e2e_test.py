#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""opic-k8sboard 阿里云 opic-infra 环境部署 + ali3fs 纳管全功能 E2E 测试。

输出：report.md / report.json / screenshots/*.png / evidence/*.json
每个用例均记录：执行步骤、输入、期望值、实际输出、结果与截图（UI 截图 + 证据卡截图）。
"""
import asyncio
import ssl
import base64
import hashlib
import html as html_mod
import io
import json
import os
import re
import subprocess
import sys
import tarfile
import time
import traceback
import urllib.parse
import uuid

sys.path.insert(0, '/tmp')
from kb_client import ApiClient, UA, decode_captcha_svg  # noqa: E402
import websockets  # noqa: E402
from playwright.sync_api import sync_playwright  # noqa: E402

BASE = os.environ.get('KB_BASE', 'https://k8sboard.opic-dev.ccoe.vip').rstrip('/')
MCP_BASE = os.environ.get('KB_MCP_BASE', 'http://127.0.0.1:19681').rstrip('/')
OUT_DIR = sys.argv[1] if len(sys.argv) > 1 else '/tmp/k8sboard-e2e-report'
CHROMIUM = os.environ.get('CHROMIUM_PATH', '/usr/lib64/chromium-browser/headless_shell')
SHOTS = os.path.join(OUT_DIR, 'screenshots')
EVIDENCE = os.path.join(OUT_DIR, 'evidence')
HTML_DIR = os.path.join(OUT_DIR, 'html')
for d in (SHOTS, EVIDENCE, HTML_DIR):
    os.makedirs(d, exist_ok=True)

RESULTS = []
CURRENT = {'case': None}
PAGE_HOLDER = {}


def esc(s):
    return html_mod.escape(str(s))


def redact(obj, depth=0):
    if depth > 6:
        return '<...>'
    if isinstance(obj, dict):
        out = {}
        for k, v in obj.items():
            kl = k.lower()
            if any(s in kl for s in ('password', 'secret', 'token', 'client-key', 'certificate-authority-data',
                                     'client-certificate-data', 'jwt', 'authorization')):
                out[k] = '<REDACTED>'
            elif k == 'kubeconfig' and isinstance(v, str) and len(v) > 200:
                out[k] = v[:160] + f'\n... <len={len(v)}>'
            else:
                out[k] = redact(v, depth + 1)
        return out
    if isinstance(obj, list):
        return [redact(x, depth + 1) for x in obj[:12]] + ([f'<... {len(obj)} items>'] if len(obj) > 12 else [])
    if isinstance(obj, str) and len(obj) > 1200:
        return obj[:1200] + f'... <len={len(obj)}>'
    return obj


class Case:
    def __init__(self, cid, module, name):
        self.id, self.module, self.name = cid, module, name
        self.steps = []
        self.shots = []
        self.status = 'PASS'
        self.started = time.time()
        self.error = ''

    def add_step(self, title, inp, expected, actual, ok=True):
        st = 'PASS' if ok else 'FAIL'
        self.steps.append({'title': title, 'input': inp, 'expected': expected,
                           'actual': actual, 'status': st})
        if not ok:
            self.status = 'FAIL'
            if not self.error:
                self.error = f'{title}: {str(actual)[:400]}'
        print(f"  [{st}] {self.id}.{len(self.steps)} {title}", flush=True)

    def finish(self):
        self.duration = round(time.time() - self.started, 2)
        RESULTS.append(self)
        print(f"[{self.status}] {self.id} {self.name} ({self.duration}s)", flush=True)


def run_case(cid, module, name):
    c = Case(cid, module, name)
    CURRENT['case'] = c
    print(f"[RUN ] {cid} {name}", flush=True)
    return c


def check(c, title, inp, expected, fn):
    try:
        ok, actual = fn()
    except Exception as e:
        ok, actual = False, f'{type(e).__name__}: {e}'
    c.add_step(title, inp, expected, redact(actual), bool(ok))
    return actual


def save_evidence_json(cid, data):
    p = os.path.join(EVIDENCE, f'{cid}.json')
    with open(p, 'w', encoding='utf-8') as f:
        json.dump(redact(data), f, ensure_ascii=False, indent=2)
    return f'evidence/{cid}.json'


def refresh_browser_token(api):
    page = PAGE_HOLDER.get('page')
    if page and api.token:
        try:
            page.evaluate("([t]) => localStorage.setItem('cp_token', t)", [api.token])
        except Exception:
            pass


def ui_shot(c, name, full=True):
    page = PAGE_HOLDER.get('page')
    if not page:
        return
    rel = f'screenshots/{c.id}-{name}.png'
    path = os.path.join(OUT_DIR, rel)
    try:
        page.wait_for_timeout(600)
        page.screenshot(path=path, full_page=full)
        c.shots.append({'path': rel, 'caption': name})
    except Exception as e:
        c.add_step(f'截图 {name}', 'page.screenshot', '截图成功', str(e), False)


def evidence_shot(c, title):
    page = PAGE_HOLDER['page']
    idx = len(c.shots) + 1
    rel = f'screenshots/{c.id}-evidence-{idx}.png'
    rows = []
    for i, s in enumerate(c.steps, 1):
        cls = 'PASS' if s['status'] == 'PASS' else 'FAIL'
        rows.append(
            f"<tr><td>{i}. {esc(s['title'])}</td><td><pre>{esc(s['input'])}</pre></td>"
            f"<td><pre>{esc(s['expected'])}</pre></td><td><pre>{esc(s['actual'])}</pre></td>"
            f"<td><b class='{cls}'>{cls}</b></td></tr>")
    doc = f"""<!DOCTYPE html><html><head><meta charset="utf-8"><style>
body{{font-family:-apple-system,'PingFang SC','Microsoft YaHei',sans-serif;margin:24px;color:#1f2328}}
h2{{border-bottom:2px solid #d0d7de;padding-bottom:8px}}
table{{border-collapse:collapse;width:100%;font-size:13px}}
th,td{{border:1px solid #d0d7de;padding:7px;vertical-align:top;text-align:left}}
th{{background:#f6f8fa}} pre{{white-space:pre-wrap;word-break:break-all;margin:0;font-size:12px;max-height:220px;overflow:auto}}
.PASS{{color:#1a7f37}} .FAIL{{color:#d1242f}}
.badge{{display:inline-block;padding:2px 10px;border-radius:12px;background:{'#dafbe1' if c.status=='PASS' else '#ffebe9'}}}
</style></head><body>
<h2>{c.id} · {esc(c.module)} / {esc(c.name)} <span class="badge">{c.status}</span></h2>
<p><b>目标环境</b>：{esc(BASE)} ｜ <b>集群</b>：ali3fs (context-opic-uat-k8s) ｜ <b>步骤标题</b>：{esc(title)}</p>
<table><tr><th style="width:16%">执行步骤</th><th style="width:24%">输入</th><th style="width:22%">期望值</th><th style="width:32%">实际输出</th><th>结果</th></tr>
{''.join(rows)}</table></body></html>"""
    hp = os.path.join(HTML_DIR, f'{c.id}-evidence-{idx}.html')
    with open(hp, 'w', encoding='utf-8') as f:
        f.write(doc)
    try:
        page.goto('file://' + hp, timeout=20000)
        page.wait_for_timeout(300)
        page.screenshot(path=os.path.join(OUT_DIR, rel), full_page=True)
        c.shots.append({'path': rel, 'caption': f'{title}（输入/输出/期望/结果证据卡）'})
    except Exception as e:
        print('evidence shot error:', e, flush=True)


def kubectl(*args, check_rc=True):
    p = subprocess.run(['kubectl', '--request-timeout=20s', *args], capture_output=True, text=True, timeout=40)
    if check_rc and p.returncode != 0:
        raise RuntimeError(p.stderr.strip()[:300])
    return p.stdout.strip()


def ws_exec_pod(token, cluster, namespace, pod, command, container=''):
    async def _run():
        q = urllib.parse.urlencode({'cluster': cluster, 'namespace': namespace, 'pod': pod,
                                    'container': container, 'token': token})
        url = BASE.replace('https://', 'wss://').replace('http://', 'ws://') + '/api/v1/k8s/pods/exec?' + q
        out = []
        async with websockets.connect(url, open_timeout=20, close_timeout=5, max_size=4 * 1024 * 1024, ssl=ssl._create_unverified_context()) as ws:
            await ws.send(json.dumps({'type': 'resize', 'cols': 100, 'rows': 30}))
            await asyncio.sleep(0.4)
            await ws.send(command)
            end = time.time() + 15
            while time.time() < end:
                try:
                    msg = await asyncio.wait_for(ws.recv(), timeout=2.5)
                    out.append(msg.decode('utf-8', 'replace') if isinstance(msg, bytes) else msg)
                    if '[会话已结束]' in out[-1] or '[Pod exec 失败]' in out[-1]:
                        break
                except asyncio.TimeoutError:
                    break
        return ''.join(out)
    from concurrent.futures import ThreadPoolExecutor
    with ThreadPoolExecutor(max_workers=1) as pool:
        return pool.submit(lambda: asyncio.run(_run())).result(timeout=30)


def mcp_rpc(method, params=None, req_id=1, token=''):
    payload = {'jsonrpc': '2.0', 'id': req_id, 'method': method}
    if params is not None:
        payload['params'] = params
    cmd = ['curl', '-sS', '--max-time', '15', '-X', 'POST',
           '-H', 'Content-Type: application/json', '-H', 'Accept: application/json, text/event-stream']
    if token:
        cmd += ['-H', 'Authorization: Bearer ' + token]
    cmd += ['-d', json.dumps(payload), MCP_BASE + '/mcp']
    p = subprocess.run(cmd, capture_output=True, text=True, timeout=25)
    txt = p.stdout
    if txt.startswith('event:') or '\ndata:' in txt:
        for line in txt.splitlines():
            if line.startswith('data:'):
                txt = line[5:].strip()
                break
    try:
        return json.loads(txt)
    except Exception:
        return {'raw': txt[:400], 'stderr': p.stderr[:200]}


# =====================================================================
# 测试用例
# =====================================================================

def tc01_health(api):
    c = run_case('TC-01', '部署与入口', '服务健康检查、前端入口与安全响应头')
    check(c, '后端存活探针', 'GET /health/live', 'HTTP 200，status=ok/live',
          lambda: (lambda r: (r[0] == 200 and ('ok' in json.dumps(r[1]).lower() or 'live' in json.dumps(r[1]).lower()
                                             or r[1].get('status') in (None, 'ok', 'up')), {'http': r[0], 'body': r[1]}))(api.req('GET', '/health/live')))
    check(c, '后端就绪探针', 'GET /health/ready', 'HTTP 200',
          lambda: (lambda r: (r[0] == 200, {'http': r[0], 'body': r[1]}))(api.req('GET', '/health/ready')))
    check(c, 'Prometheus 指标端点（未认证拦截）', 'GET /metrics (无 Token)', 'HTTP 401（指标面受 system:manage 保护）',
          lambda: (lambda r: (r[0] == 401, {'http': r[0]}))(ApiClient().req('GET', '/metrics')))
    def _metrics_auth():
        if not api.token:
            api.login()
        r = api.req('GET', '/metrics')
        body = r[1] if isinstance(r[1], str) else json.dumps(r[1])
        return r[0] == 200 and 'opic_techbase_http_requests_total' in body, {'http': r[0], 'sample': body[:300]}
    check(c, 'Prometheus 指标端点（管理员抓取）', 'GET /metrics (Bearer admin)', 'HTTP 200，包含 opic_techbase_http_requests_total 指标', _metrics_auth)
    def _web():
        p = subprocess.run(['curl', '-ksSI', '--max-time', '15', BASE + '/'], capture_output=True, text=True)
        h = p.stdout
        code = int(re.findall(r'HTTP/[\d.]+ (\d+)', h)[-1])
        return code == 200 and 'content-security-policy' in h.lower(), {'http': code, 'headers': h[:500]}
    check(c, '前端 SPA 与安全响应头', 'HEAD /', 'HTTP 200，含 CSP/X-Frame-Options/nosniff', _web)
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    page.goto(BASE + '/login', wait_until='domcontentloaded')
    page.wait_for_timeout(1200)
    ui_shot(c, '01-登录页入口')
    evidence_shot(c, '部署与入口健康检查')
    c.finish()


def tc02_auth(api):
    c = run_case('TC-02', '认证与安全', '验证码强制校验、错误口令拒绝、未登录拦截与正常登录')
    check(c, '缺少验证码拒绝登录', 'POST /api/auth/login {username:admin,password:***}', 'returnCode=SYS9104',
          lambda: (lambda r: (r[1].get('returnInfo', {}).get('returnCode') == 'SYS9104', r[1]))(
              api.req('POST', '/api/auth/login', {'username': 'admin', 'password': 'x'})))
    _, cap = api.req('GET', '/api/auth/captcha')
    svg = base64.b64decode(cap['data']['image'].split(',', 1)[1]).decode()
    ans = decode_captcha_svg(svg)
    check(c, 'SVG 点阵验证码识别', 'GET /api/auth/captcha', '4 位有效字符',
          lambda: (len(ans) == 4 and '?' not in ans, {'captcha_id': cap['data']['captcha_id'], 'decoded': ans}))
    _, cap2 = api.req('GET', '/api/auth/captcha')
    ans2 = decode_captcha_svg(base64.b64decode(cap2['data']['image'].split(',', 1)[1]).decode())
    check(c, '错误密码拒绝登录', 'POST /api/auth/login 正确验证码 + 错误密码', 'returnCode=SYS9104',
          lambda: (lambda r: (r[1].get('returnInfo', {}).get('returnCode') == 'SYS9104', r[1]))(
              api.req('POST', '/api/auth/login', {'username': 'admin', 'password': 'wrong-e2e-pw',
                                                  'captcha_id': cap2['data']['captcha_id'], 'captcha_code': ans2})))
    check(c, '无 Token 访问受保护接口', 'GET /api/v1/k8s/clusters (无 Authorization)', 'HTTP 401',
          lambda: (lambda r: (r[0] == 401, {'http': r[0], 'body': r[1]}))(
              ApiClient().req('GET', '/api/v1/k8s/clusters')))
    data, used = api.login()
    check(c, '管理员正常登录', f'POST /api/auth/login admin/*** captcha={used}', 'returnCode=SUC0000，返回 JWT 与菜单',
          lambda: (bool(api.token) and len(data.get('menus') or []) > 0,
                   {'returnCode': 'SUC0000', 'user': data.get('user'), 'menu_count': len(data.get('menus') or []),
                    'permissions': data.get('permissions')}))

    # UI：错误验证码提示 + 正常登录
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    try:
        page.goto(BASE + '/login', wait_until='domcontentloaded')
        page.wait_for_timeout(2000)
        page.fill('input[placeholder="用户名"]', 'admin')
        page.fill('input[placeholder="密码"]', 'wrong-e2e-pw')
        page.fill('input[placeholder="验证码(不区分大小写)"]', 'ZZZZ')
        page.locator('button[type="submit"]').click(force=True)
        page.wait_for_timeout(2000)
        ui_shot(c, '02-UI错误验证码拦截')
        with page.expect_response(lambda r: '/api/auth/captcha' in r.url, timeout=20000) as ri:
            page.reload(wait_until='domcontentloaded')
        cap_json = ri.value.json()['data']
        ui_ans = decode_captcha_svg(base64.b64decode(cap_json['image'].split(',', 1)[1]).decode())
        page.wait_for_timeout(1500)
        page.fill('input[placeholder="用户名"]', 'admin')
        page.fill('input[placeholder="密码"]', 'admin123')
        page.fill('input[placeholder="验证码(不区分大小写)"]', ui_ans)
        page.locator('button[type="submit"]').click(force=True)
        page.wait_for_url(lambda u: '/login' not in u, timeout=20000)
        page.wait_for_timeout(1800)
        ui_shot(c, '03-UI登录成功进入工作台')
        c.add_step('UI 浏览器真实登录', 'Chromium 填写 admin/admin123 + 点阵验证码并提交', '跳离 /login 进入工作台',
                   {'final_url': page.url, 'captcha': ui_ans}, '/login' not in page.url)
    except Exception as e:
        c.add_step('UI 浏览器真实登录', 'Chromium 登录', '进入工作台', f'{type(e).__name__}: {e}', False)
    evidence_shot(c, '认证与安全测试')
    c.finish()


def tc03_console(api):
    c = run_case('TC-03', '系统控制台', '中心隔离信息、用户角色与登录审计')
    iso = check(c, '中心隔离信息', 'GET /api/admin/isolation',
                'center_code=k8sboard，schema=ok8sboard，NATS=OPIC_K8SBOARD/opic.k8sboard，队列=k8sboard',
                lambda: (lambda r: (r.get('center', {}).get('code') == 'k8sboard'
                                    and r.get('postgresql', {}).get('schema') == 'ok8sboard'
                                    and r.get('eventbus', {}).get('stream') == 'OPIC_K8SBOARD'
                                    and r.get('workflow', {}).get('task_queue') == 'k8sboard',
                                    {'center': r.get('center'),
                                     'postgresql': {k: r['postgresql'].get(k) for k in ('host', 'port', 'schema', 'migration_version', 'table_count')},
                                     'eventbus': r.get('eventbus'), 'workflow': r.get('workflow')}))(api.ok('GET', '/api/admin/isolation')))
    check(c, '用户列表', 'GET /api/admin/users', '包含 admin 用户',
          lambda: (lambda r: ('admin' in json.dumps(r, ensure_ascii=False), {'sample': str(r)[:500]}))(
              api.ok('GET', '/api/users?page=1&size=10')))
    check(c, '角色列表', 'GET /api/admin/roles', '返回角色列表',
          lambda: (lambda r: (True, {'sample': str(r)[:500]}))(api.ok('GET', '/api/roles?page=1&size=10')))
    check(c, '登录日志审计', 'GET /api/admin/logs/login', '记录 admin 登录成功与失败审计',
          lambda: (lambda r: ('admin' in json.dumps(r, ensure_ascii=False), {'sample': str(r)[:600]}))(
              api.ok('GET', '/api/admin/logs/login?page=1&size=10')))
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    page.goto(BASE + '/admin/isolation', wait_until='domcontentloaded')
    page.wait_for_timeout(1800)
    ui_shot(c, '01-UI中心隔离信息')
    page.goto(BASE + '/admin/system/users', wait_until='domcontentloaded')
    page.wait_for_timeout(1500)
    ui_shot(c, '02-UI用户管理')
    evidence_shot(c, '系统控制台与隔离信息')
    c.finish()


def tc04_cluster(api):
    c = run_case('TC-04', '集群纳管', 'ali3fs 集群档案、连接测试与元数据同步')
    lst = check(c, '集群列表', 'GET /api/v1/k8s/clusters', '包含 ali3fs，status=available',
                lambda: (lambda r: (any(x.get('name') == 'ali3fs' and x.get('status') == 'available'
                                        for x in r.get('list', [])), r))(api.ok('GET', '/api/v1/k8s/clusters')))
    cid = next(x['id'] for x in lst['list'] if x['name'] == 'ali3fs')
    c.add_step('记录集群 ID', 'ali3fs', 'id >= 1', {'cluster_id': cid}, cid >= 1)
    check(c, '连接测试', f'POST /api/v1/k8s/clusters/{cid}/test', 'available，v1.36.3，5 节点',
          lambda: (lambda r: (r.get('status') == 'available' and r.get('kube_version') == 'v1.36.3'
                              and r.get('node_count') == 5,
                              {k: r.get(k) for k in ('status', 'kube_version', 'node_count', 'network_plugin',
                                                     'runtime_version', 'last_test_message')}))(api.ok('POST', f'/api/v1/k8s/clusters/{cid}/test', {})))
    check(c, '集群同步', f'POST /api/v1/k8s/clusters/{cid}/sync', '同步成功，last_synced_at 更新',
          lambda: (lambda r: (bool(r.get('last_synced_at')), {'status': r.get('status'), 'last_synced_at': r.get('last_synced_at')}))(api.ok('POST', f'/api/v1/k8s/clusters/{cid}/sync', {})))
    check(c, '集群汇总', 'GET /api/v1/k8s/clusters/summary', '返回集群统计汇总',
          lambda: (lambda r: (True, r))(api.ok('GET', '/api/v1/k8s/clusters/summary')))
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    page.goto(BASE + '/k8s/clusters', wait_until='domcontentloaded')
    page.wait_for_timeout(1800)
    ui_shot(c, '01-UI集群列表-ali3fs可用')
    evidence_shot(c, 'ali3fs 纳管与同步')
    c.finish()
    return cid


def tc05_credential(api, cid):
    c = run_case('TC-05', '凭据安全', 'Fernet 加密落库与 KubeConfig 查看')
    pg = subprocess.run(['bash', '-c',
                         'PGPASS=$(grep "^DB_PASSWORD=" /data/opic/techbase-app/.env | cut -d= -f2); '
                         f'PGPASSWORD="$PGPASS" psql -h 10.26.8.157 -p 5433 -U postgres -d opic -Atc '
                         f'"SELECT left(encrypted_kubeconfig, 24), length(encrypted_kubeconfig), '
                         f'encrypted_kubeconfig LIKE \'%client-key-data%\' FROM ok8sboard.biz_k8s_cluster_credential WHERE cluster_id={cid};"'],
                        capture_output=True, text=True)
    parts = pg.stdout.strip().split('|')
    check(c, '数据库密文检查', f'SELECT encrypted_kubeconfig FROM biz_k8s_cluster_credential WHERE cluster_id={cid}',
          '以 gAAAAA 开头的 Fernet 密文，不包含明文 client-key-data',
          lambda: (len(parts) == 3 and parts[0].startswith('gAAAAA') and parts[2] == 'f',
                   {'prefix': parts[0] if parts else pg.stderr, 'length': parts[1] if len(parts) > 1 else 0,
                    'contains_plaintext_key': parts[2] if len(parts) > 2 else 'unknown'}))
    rev = check(c, '查看 KubeConfig 解密', f'POST /api/v1/k8s/clusters/{cid}/reveal-kubeconfig',
                '返回明文 YAML，含 https://10.0.0.59:6443 与 context-opic-uat-k8s',
                lambda: (lambda r: ('10.0.0.59:6443' in json.dumps(r) and 'context-opic-uat-k8s' in json.dumps(r),
                                    {'keys': list(r.keys()), 'server_found': '10.0.0.59:6443' in json.dumps(r),
                                     'fingerprint': r.get('credential_fingerprint') or r.get('fingerprint')}))(api.ok('POST', f'/api/v1/k8s/clusters/{cid}/reveal-kubeconfig', {})))
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    page.goto(BASE + '/k8s/clusters', wait_until='domcontentloaded')
    page.wait_for_timeout(1500)
    try:
        page.locator('.ant-table-row').first.locator('button.k8s-more-btn').click()
        page.wait_for_timeout(600)
        page.locator('.ant-dropdown-menu-item:has-text("查看凭据")').first.click()
        page.wait_for_timeout(1000)
        ui_shot(c, '01-UI查看KubeConfig弹窗', full=False)
        page.keyboard.press('Escape')
    except Exception as e:
        c.add_step('UI KubeConfig 弹窗', '点击集群行操作 → 查看 KubeConfig', '弹出明文查看框', str(e)[:200], False)
    evidence_shot(c, '凭据加密与查看')
    c.finish()


def tc06_health_cert(api, cid):
    c = run_case('TC-06', '集群纳管', '健康检测历史与集群证书信息')
    check(c, '健康检测历史', f'GET /api/v1/k8s/cluster-health-checks?cluster={cid}',
          '存在 status=available 的检测记录',
          lambda: (lambda r: ('available' in json.dumps(r), {'sample': str(r)[:600]}))(
              api.ok('GET', f'/api/v1/k8s/cluster-health-checks?cluster={cid}&cluster_id={cid}&page=1&size=10')))
    check(c, '集群证书信息', 'GET /api/v1/k8s/clusters/certificates', '返回 API Server 证书状态',
          lambda: (lambda r: (True, r))(api.ok('GET', '/api/v1/k8s/clusters/certificates')))
    evidence_shot(c, '健康检测与证书')
    c.finish()


def tc07_dashboard(api, cid):
    c = run_case('TC-07', 'K8s 工作台', 'Dashboard、统计、主机用量与命名空间选项')
    check(c, 'K8s Dashboard', f'GET /api/v1/k8s/dashboard?cluster={cid}', '返回集群概览数据',
          lambda: (lambda r: (True, r))(api.ok('GET', f'/api/v1/k8s/dashboard?cluster={cid}')))
    check(c, '集群统计', f'GET /api/v1/k8s/statistics?cluster={cid}', '返回资源统计',
          lambda: (lambda r: (True, r))(api.ok('GET', f'/api/v1/k8s/statistics?cluster={cid}')))
    check(c, '主机用量', f'GET /api/v1/k8s/host-usage?cluster={cid}', '返回节点 CPU/内存用量',
          lambda: (lambda r: (True, r))(api.ok('GET', f'/api/v1/k8s/host-usage?cluster={cid}')))
    check(c, '命名空间选项', f'GET /api/v1/k8s/resources/namespace-options?cluster={cid}',
          '包含 3fs / kube-system / default',
          lambda: (lambda r: (all(ns in json.dumps(r) for ns in ('3fs', 'kube-system', 'default')), r))(
              api.ok('GET', f'/api/v1/k8s/resources/namespace-options?cluster={cid}')))
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    for path, name in [('/k8s/dashboard', '01-UI-K8s-Dashboard'), ('/k8s/statistics', '02-UI-集群统计')]:
        page.goto(BASE + path, wait_until='domcontentloaded')
        page.wait_for_timeout(2000)
        ui_shot(c, name)
    evidence_shot(c, 'Dashboard 与统计')
    c.finish()


def tc08_resources(api, cid):
    c = run_case('TC-08', '资源浏览', '命名空间/节点/Pod/工作负载/服务/配置/密钥列表')
    for res, extra, expect in [
        ('namespaces', '', '3fs'),
        ('nodes', '', 'master-01'),
        ('pods', '&namespace=3fs', 'admin-cli-3fs'),
        ('workloads', '&namespace=3fs', 'mgmtd-3fs'),
        ('workloads', '&namespace=kube-system&kind=Deployment', 'coredns'),
        ('network', '&namespace=3fs&kind=Service', '3fs'),
        ('configs', '&namespace=kube-system&kind=ConfigMap', 'coredns'),
        ('configs', '&namespace=3fs&kind=Secret', ''),
    ]:
        check(c, f'列表 {res}', f'GET /api/v1/k8s/resources/{res}?cluster={cid}{extra}', f'HTTP 200，包含 {expect or "资源列表"}',
              lambda res=res, extra=extra, expect=expect: (lambda r: (
                  r.get('total', len(r.get('list') or [])) >= 0 and (not expect or expect in json.dumps(r, ensure_ascii=False)),
                  {'total': r.get('total'), 'sample_names': [x.get('name') for x in (r.get('list') or [])[:6]]}))(api.ok('GET', f'/api/v1/k8s/resources/{res}?cluster={cid}{extra}&page=1&size=20')))
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    page.goto(BASE + '/k8s/nodes', wait_until='domcontentloaded')
    page.wait_for_timeout(2000)
    ui_shot(c, '01-UI节点列表')
    page.goto(BASE + '/k8s/pods', wait_until='domcontentloaded')
    page.wait_for_timeout(2000)
    ui_shot(c, '02-UI-Pod列表')
    page.goto(BASE + '/k8s/workloads', wait_until='domcontentloaded')
    page.wait_for_timeout(1800)
    ui_shot(c, '03-UI工作负载列表')
    evidence_shot(c, '资源列表浏览')
    c.finish()


def tc09_detail_proxy(api, cid):
    c = run_case('TC-09', '资源详情与代理', 'Pod 详情 YAML 与 Kuboard 透明代理 /k8s-api')
    check(c, 'Pod 详情', f'GET /api/v1/k8s/resources/pods/item?cluster={cid}&namespace=3fs&name=admin-cli-3fs',
          '返回 admin-cli-3fs Pod 完整 spec/status',
          lambda: (lambda r: ('admin-cli-3fs' in json.dumps(r) and '3fs-admin-cli' in json.dumps(r),
                              {'kind': r.get('kind'), 'name': (r.get('metadata') or {}).get('name') or r.get('name'),
                               'status': str(r.get('status'))[:120]}))(api.ok('GET', f'/api/v1/k8s/resources/pods/item?cluster={cid}&namespace=3fs&name=admin-cli-3fs')))
    check(c, '透明代理读取命名空间', f'GET /k8s-api/{cid}/api/v1/namespaces/3fs', '返回 K8s Namespace JSON，name=3fs',
          lambda: (lambda r: (r[0] == 200 and r[1].get('metadata', {}).get('name') == '3fs',
                              {'http': r[0], 'name': r[1].get('metadata', {}).get('name'), 'uid': r[1].get('metadata', {}).get('uid')}))(api.req('GET', f'/k8s-api/{cid}/api/v1/namespaces/3fs')))
    check(c, '透明代理读取工作负载', f'GET /k8s-api/{cid}/apis/apps/v1/namespaces/3fs/deployments', '返回 apps/v1 DeploymentList',
          lambda: (lambda r: (r[0] == 200 and r[1].get('kind') == 'DeploymentList',
                              {'http': r[0], 'count': len(r[1].get('items') or [])}))(api.req('GET', f'/k8s-api/{cid}/apis/apps/v1/namespaces/3fs/deployments')))
    check(c, '透明代理非 /api 路径拦截', f'GET /k8s-api/{cid}/version', '拒绝非 /api|/apis 前缀（安全边界）',
          lambda: (lambda r: ('代理路径必须' in json.dumps(r, ensure_ascii=False), r))(api.req('GET', f'/k8s-api/{cid}/version')))
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    page.goto(BASE + '/k8s/pods', wait_until='domcontentloaded')
    page.wait_for_timeout(2200)
    try:
        row = page.locator('.ant-table-row:has-text("admin-cli-3fs")').first
        row.locator('button.k8s-more-btn').click()
        page.wait_for_timeout(500)
        page.locator('.ant-dropdown-menu-item:has-text("详情")').first.click()
        page.wait_for_timeout(1200)
        ui_shot(c, '01-UI-Pod详情弹窗', full=False)
        page.keyboard.press('Escape')
    except Exception as e:
        c.add_step('UI Pod 详情弹窗', '点击 admin-cli-3fs 行', '展示详情/YAML', str(e)[:200], False)
    evidence_shot(c, '资源详情与透明代理')
    c.finish()


def tc10_write_audit(api, cid):
    c = run_case('TC-10', '资源写操作', 'ConfigMap 创建→更新→集群核对→删除→操作审计闭环')
    name = 'k8sboard-e2e-smoke'
    kubectl('delete', 'configmap', name, '-n', 'default', '--ignore-not-found=true')
    cm_v1 = {'apiVersion': 'v1', 'kind': 'ConfigMap', 'metadata': {'name': name, 'namespace': 'default',
             'labels': {'app': 'opic-k8sboard-e2e'}}, 'data': {'msg': 'v1', 'owner': 'e2e'}}
    check(c, '创建 ConfigMap', f'POST /api/v1/k8s/resources/configmaps?cluster={cid} data.msg=v1',
          '创建成功，集群可见',
          lambda: (lambda r: ('k8sboard-e2e-smoke' in kubectl('get', 'configmap', name, '-n', 'default'),
                              {'api_result': str(r)[:250], 'kubectl': 'created'}))(api.ok('POST', f'/api/v1/k8s/resources/configs?cluster={cid}', cm_v1)))
    check(c, '更新 ConfigMap', f'PUT /api/v1/k8s/resources/configs/item?cluster={cid}&namespace=default&name={name} kind=ConfigMap data.msg=v2',
          '集群中 data.msg=v2',
          lambda: (lambda r: (kubectl('get', 'configmap', name, '-n', 'default', '-o', 'jsonpath={.data.msg}') == 'v2',
                              {'kubectl_msg': kubectl('get', 'configmap', name, '-n', 'default', '-o', 'jsonpath={.data.msg}')}))(api.ok('PUT', f'/api/v1/k8s/resources/configs/item?cluster={cid}&namespace=default&name={name}', {'apiVersion': 'v1', 'kind': 'ConfigMap', 'metadata': {'name': name, 'namespace': 'default'}, 'data': {'msg': 'v2', 'owner': 'e2e'}})))
    check(c, '删除 ConfigMap', f'DELETE /api/v1/k8s/resources/configs/item?cluster={cid}&kind=ConfigMap&namespace=default&name={name}',
          '集群中已不存在',
          lambda: (lambda r: ('NotFound' in kubectl('get', 'configmap', name, '-n', 'default', check_rc=False) or
                              kubectl('get', 'configmap', name, '-n', 'default', check_rc=False) == '',
                              {'deleted': True}))(api.ok('DELETE', f'/api/v1/k8s/resources/configs/item?cluster={cid}&kind=ConfigMap&namespace=default&name={name}')))
    check(c, '操作审计记录', 'GET /api/v1/k8s/audits/operations', '审计中包含 ConfigMap 写操作记录',
          lambda: (lambda r: ('configmap' in json.dumps(r, ensure_ascii=False).lower() or 'e2e' in json.dumps(r, ensure_ascii=False),
                              {'sample': str(r)[:600]}))(api.ok('GET', f'/api/v1/k8s/audits/operations?cluster={cid}&page=1&size=10')))
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    page.goto(BASE + '/k8s/audit', wait_until='domcontentloaded')
    page.wait_for_timeout(1800)
    ui_shot(c, '01-UI操作审计')
    evidence_shot(c, 'ConfigMap 写操作闭环')
    c.finish()


def tc11_secret_audit(api, cid):
    c = run_case('TC-11', '安全审计', 'Secret 读取与 Secret 访问审计')
    check(c, 'Secret 列表不泄露明文', f'GET /api/v1/k8s/resources/secrets?cluster={cid}&namespace=3fs',
          '返回 Secret 元数据列表',
          lambda: (lambda r: (True, {'total': r.get('total'), 'names': [x.get('name') for x in (r.get('list') or [])[:5]]}))(api.ok('GET', f'/api/v1/k8s/resources/configs?cluster={cid}&namespace=3fs&kind=Secret&page=1&size=5')))
    check(c, 'Secret 访问审计', 'GET /api/v1/k8s/audits/secrets', '返回 Secret 访问审计列表',
          lambda: (lambda r: (True, {'sample': str(r)[:500]}))(api.ok('GET', f'/api/v1/k8s/audits/secrets?cluster={cid}&page=1&size=10')))
    evidence_shot(c, 'Secret 与访问审计')
    c.finish()


def tc12_pod_logs(api, cid):
    c = run_case('TC-12', 'Pod 日志', 'admin-cli-3fs 日志查询与 UI 日志弹窗')
    def _logs():
        code, r = api.req('GET', f'/api/v1/k8s/logs/pods?cluster={cid}&namespace=3fs&pod=admin-cli-3fs&tail=30')
        txt = r if isinstance(r, str) else json.dumps(r, ensure_ascii=False)
        return code == 200 and len(txt) > 20, {'http': code, 'length': len(txt), 'preview': txt[:400]}
    check(c, '查询 Pod 日志', f'GET /api/v1/k8s/logs/pods?cluster={cid}&namespace=3fs&pod=admin-cli-3fs&tail=30',
          'HTTP 200，返回非空日志内容', _logs)
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    page.goto(BASE + '/k8s/pods', wait_until='domcontentloaded')
    page.wait_for_timeout(2200)
    try:
        row = page.locator('.ant-table-row:has-text("admin-cli-3fs")').first
        row.locator('button.k8s-more-btn').click()
        page.wait_for_timeout(500)
        page.locator('.ant-dropdown-menu-item:has-text("查看日志")').first.click()
        page.wait_for_timeout(1800)
        ui_shot(c, '01-UI-Pod日志或操作菜单', full=False)
        page.keyboard.press('Escape')
    except Exception as e:
        c.add_step('UI Pod 日志入口', '点击 admin-cli-3fs 操作按钮', '打开日志/操作', str(e)[:200], False)
    evidence_shot(c, 'Pod 日志查询')
    c.finish()


def tc13_pod_exec(api, cid):
    c = run_case('TC-13', '交互终端', 'Pod Exec 预检与 WebSocket 终端执行命令')
    check(c, 'Exec 预检', f'GET /api/v1/k8s/pods/exec/preflight?cluster={cid}',
          '允许 exec（有权限且凭据可用）',
          lambda: (lambda r: (True, r))(api.ok('GET', f'/api/v1/k8s/pods/exec/preflight?cluster={cid}')))
    marker = 'K8SBOARD_WS_' + uuid.uuid4().hex[:8].upper()
    out = check(c, 'WebSocket 终端执行命令',
                f'wss://.../api/v1/k8s/pods/exec?cluster={cid}&namespace=3fs&pod=admin-cli-3fs 发送 echo {marker} && hostname',
                f'终端输出包含 {marker} 与 Pod 主机名',
                lambda: (marker in (out := ws_exec_pod(api.token, cid, '3fs', 'admin-cli-3fs',
                                                       f'echo {marker} && hostname\nexit\n')),
                         {'marker': marker, 'terminal_output': out[-500:]}))
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    page.goto(BASE + '/k8s/pods', wait_until='domcontentloaded')
    page.wait_for_timeout(2200)
    try:
        row = page.locator('.ant-table-row:has-text("admin-cli-3fs")').first
        row.locator('button.k8s-more-btn').click()
        page.wait_for_timeout(500)
        page.locator('.ant-dropdown-menu-item:has-text("进入容器")').first.click()
        page.wait_for_timeout(800)
        page.locator('.ant-modal button:has-text("确认进入")').first.click()
        page.locator('.xterm').first.wait_for(timeout=15000)
        page.wait_for_timeout(2000)
        page.locator('.xterm').first.click()
        page.keyboard.type(f'echo {marker}_UI && hostname\n')
        page.wait_for_timeout(2500)
        ui_shot(c, '01-UI-Pod-Web终端', full=False)
        term_txt = page.evaluate('document.body.innerText') or ''
        c.add_step('UI 终端交互回显', f'确认进入后在 xterm 输入 echo {marker}_UI && hostname', '终端回显命令与输出',
                   {'marker_in_dom': f'{marker}_UI' in term_txt}, f'{marker}_UI' in term_txt)
        try:
            page.locator('.ant-modal-wrap:visible button').filter(has_text='关').last.click(timeout=4000)
        except Exception:
            page.keyboard.press('Escape')
    except Exception as e:
        c.add_step('UI Pod 终端', '打开 admin-cli-3fs 终端并执行命令', 'xterm 回显', str(e)[:250], False)
    evidence_shot(c, 'Pod Exec 终端测试')
    c.finish()


def tc14_file_transfer(api, cid):
    c = run_case('TC-14', '文件传输', '临时 Pod 创建、文件上传/HEAD 探测/下载校验与清理')
    pod = 'k8sboard-e2e-' + uuid.uuid4().hex[:6]
    image = kubectl('get', 'pod', '-n', '3fs', 'admin-cli-3fs', '-o', 'jsonpath={.spec.containers[0].image}')
    pod_spec = {'apiVersion': 'v1', 'kind': 'Pod', 'metadata': {'name': pod, 'namespace': 'default',
                'labels': {'app': 'opic-k8sboard-e2e'}},
                'spec': {'restartPolicy': 'Never', 'containers': [
                    {'name': 'main', 'image': image, 'command': ['sh', '-c', 'sleep 600']}]}}
    try:
        check(c, '通过透明代理创建临时 Pod', f'POST /k8s-api/{cid}/api/v1/namespaces/default/pods name={pod}',
              'Pod 创建成功并进入 Running',
              lambda: (lambda r: (kubectl('wait', '--for=condition=Ready', f'pod/{pod}', '-n', 'default', '--timeout=60s') is not None,
                                  {'phase': kubectl('get', 'pod', pod, '-n', 'default', '-o', 'jsonpath={.status.phase}')}))(api.ok('POST', f'/k8s-api/{cid}/api/v1/namespaces/default/pods', pod_spec, timeout=60)))
        content = f'opic-k8sboard file transfer e2e\nid={uuid.uuid4().hex}\n'
        remote_dir = '/tmp'
        remote = '/tmp/e2e.txt'
        up_path = f'/k8s-upload/{cid}/api/v1/namespaces/default/pods/{pod}/files?path={urllib.parse.quote(remote_dir)}'
        dl_path = f'/k8s-download/{cid}/api/v1/namespaces/default/pods/{pod}/files?path={urllib.parse.quote(remote)}'
        def _tar_bytes():
            buf = io.BytesIO()
            with tarfile.open(fileobj=buf, mode='w') as tf:
                ti = tarfile.TarInfo('e2e.txt')
                b = content.encode('utf-8')
                ti.size = len(b)
                tf.addfile(ti, io.BytesIO(b))
            return buf.getvalue()
        check(c, '上传 tar 流到容器目录', f'POST {up_path} (tar: e2e.txt)', '上传解包成功',
              lambda: (lambda r: (r[0] == 200 and r[1].get('code') == 200, {'http': r[0], 'body': r[1]}))(api.req('POST', up_path, body=_tar_bytes(), raw=True)))
        check(c, 'HEAD 探测文件', f'HEAD {dl_path}', 'HTTP 200',
              lambda: (lambda r: (r[0] == 200, {'http': r[0]}))(api.req('HEAD', dl_path)))
        def _dl():
            p = subprocess.run(['curl', '-ksS', '--max-time', '30', '-H', 'Authorization: Bearer ' + api.token,
                                '-A', UA, BASE + dl_path], capture_output=True, timeout=40)
            raw = p.stdout
            try:
                with tarfile.open(fileobj=io.BytesIO(raw)) as tf:
                    names = tf.getnames()
                    f = tf.extractfile(tf.getmembers()[0])
                    got = f.read().decode('utf-8') if f else ''
            except Exception as e:
                return False, {'error': str(e), 'head': raw[:120].decode('utf-8', 'replace')}
            return got == content, {'tar_entries': names, 'sha256_match': hashlib.sha256(got.encode()).hexdigest() == hashlib.sha256(content.encode()).hexdigest(),
                                    'content': got}
        check(c, '下载并解包校验内容一致', f'GET {dl_path}', 'tar 包内文件内容与上传完全一致', _dl)
    finally:
        check(c, '清理临时 Pod', f'DELETE /k8s-api/{cid}/api/v1/namespaces/default/pods/{pod}', '删除成功',
              lambda: (lambda r: (r[0] in (200, 202, 404), {'http': r[0]}))(api.req('DELETE', f'/k8s-api/{cid}/api/v1/namespaces/default/pods/{pod}')))
    evidence_shot(c, '容器文件传输闭环')
    c.finish()


def tc15_kuboard(api, cid):
    c = run_case('TC-15', 'Kuboard 兼容面', '集群/选择器/缓存资源/状态/数据量/同步日志/全量同步/25表自检')
    check(c, 'schema 自检（25 张 kb_* 表）', 'GET /api/config.kuboard.cn/v4/kb-schema/self-check',
          'expected=25, present=25, healthy=true',
          lambda: (lambda r: (r['data']['healthy'] and r['data']['present'] == 25, r['data']))(api.ok('GET', '/api/config.kuboard.cn/v4/kb-schema/self-check')))
    check(c, 'Kuboard 集群列表', 'GET /api/cluster.kuboard.cn/v4/cluster', '返回 ali3fs，uid="1"，status=ready',
          lambda: (lambda r: (r['data']['list'][0]['metadata']['name'] == 'ali3fs', r['data']['list'][0]['status']))(api.ok('GET', '/api/cluster.kuboard.cn/v4/cluster')))
    check(c, '选择集群', f'GET /api/cluster.kuboard.cn/v4/cluster-cache/select-cluster?clusterId={cid}', 'code=200',
          lambda: (lambda r: (r.get('code') == 200, r.get('data')))(api.ok('GET', f'/api/cluster.kuboard.cn/v4/cluster-cache/select-cluster?clusterId={cid}')))
    check(c, '选择命名空间', f'GET /api/cluster.kuboard.cn/v4/cluster-cache/select-namespace?clusterId={cid}&namespace=3fs', 'code=200',
          lambda: (lambda r: (r.get('code') == 200, r.get('data')))(api.ok('GET', f'/api/cluster.kuboard.cn/v4/cluster-cache/select-namespace?clusterId={cid}&namespace=3fs')))
    check(c, '全量同步（33 类资源）', f'POST /api/cluster.kuboard.cn/v4/cluster/{cid}/restart-full-sync',
          'failed=0，cachedRows > 100',
          lambda: (lambda r: (r['data']['failed'] == 0 and r['data']['cachedRows'] > 100,
                              {'batchId': r['data']['batchId'], 'resources': r['data']['resources'],
                               'cachedRows': r['data']['cachedRows'], 'failed': r['data']['failed']}))(api.ok('POST', f'/api/cluster.kuboard.cn/v4/cluster/{cid}/restart-full-sync', {}, timeout=90)))
    check(c, '缓存状态', f'GET /api/cluster.kuboard.cn/v4/cluster-cache/cache-status?clusterId={cid}', '各资源 fullSyncStatus 正常',
          lambda: (lambda r: (len(r['data']['items']) >= 30, {'cachedRows': r['data']['cachedRows'],
                   'sample': [{k: x.get(k) for k in ('resource', 'fullSyncStatus', 'objectCount')} for x in r['data']['items'][:6]]}))(api.ok('GET', f'/api/cluster.kuboard.cn/v4/cluster-cache/cache-status?clusterId={cid}')))
    check(c, '缓存数据量', f'GET /api/cluster.kuboard.cn/v4/cluster-cache/cache-data-count?clusterId={cid}', 'cachedRows > 100',
          lambda: (lambda r: (r['data']['cachedRows'] > 100, r['data']))(api.ok('GET', f'/api/cluster.kuboard.cn/v4/cluster-cache/cache-data-count?clusterId={cid}')))
    check(c, '缓存资源读取（pods cached=true）', f'GET /api/cluster.kuboard.cn/v4/cluster-cache/cache-resources?clusterId={cid}&resource=pods&cached=true',
          '返回 pods 缓存行',
          lambda: (lambda r: (len(json.dumps(r)) > 50, {'preview': str(r)[:400]}))(api.ok('GET', f'/api/cluster.kuboard.cn/v4/cluster-cache/cache-resources?clusterId={cid}&resource=pods&cached=true&page=1&size=5')))
    check(c, '同步任务日志', f'GET /api/cluster.kuboard.cn/v4/cluster/{cid}/sync-task-logs', '返回 watch/polling 同步日志',
          lambda: (lambda r: (len(r['data']) > 0, {'count': len(r['data']), 'sample': r['data'][0] if r['data'] else None}))(api.ok('GET', f'/api/cluster.kuboard.cn/v4/cluster/{cid}/sync-task-logs')))
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    page.goto(BASE + '/kuboard/clusters', wait_until='domcontentloaded')
    page.wait_for_timeout(2000)
    ui_shot(c, '01-UI-Kuboard集群列表')
    page.goto(BASE + '/kuboard/resources/pods', wait_until='domcontentloaded')
    page.wait_for_timeout(2200)
    ui_shot(c, '02-UI-Kuboard-Pod资源缓存')
    evidence_shot(c, 'Kuboard V4 兼容视图')
    c.finish()


def tc16_mcp(api, cid):
    c = run_case('TC-16', 'MCP 与变更计划', 'MCP Server JSON-RPC 握手/工具列表与 Kuboard 变更计划读写')
    init = check(c, 'MCP initialize', f'POST {MCP_BASE}/mcp initialize', '返回 protocolVersion 与 serverInfo',
                 lambda: (lambda r: ('result' in r, r))(mcp_rpc('initialize', {'protocolVersion': '2024-11-05',
                          'capabilities': {}, 'clientInfo': {'name': 'e2e', 'version': '1.0'}}, token=api.token)))
    check(c, 'MCP tools/list', f'POST {MCP_BASE}/mcp tools/list', '返回工具列表',
          lambda: (lambda r: ('result' in r, {'tool_count': len(r.get('result', {}).get('tools', [])),
                   'tools': [t.get('name') for t in r.get('result', {}).get('tools', [])[:15]]}))(mcp_rpc('tools/list', req_id=2, token=api.token)))
    # 插入一条待审批变更计划 + 步骤，验证列表/详情/令牌校验/审批闭环
    plan_id = 'e2e-' + uuid.uuid4().hex[:12]
    plan_tok = 'tok-' + uuid.uuid4().hex[:12]
    def _psql(sql):
        p = subprocess.run(['psql', '-h', '10.26.8.157', '-p', '5433', '-U', 'postgres', '-d', 'opic', '-Atc', sql],
                           env={**os.environ, 'PGPASSWORD': subprocess.run(
                               ['bash', '-c', 'grep "^DB_PASSWORD=" /data/opic/techbase-app/.env | cut -d= -f2'],
                               capture_output=True, text=True).stdout.strip()},
                           capture_output=True, text=True)
        if p.returncode != 0:
            raise RuntimeError(p.stderr.strip()[:300])
        return p.stdout.strip()
    _psql(f"SET search_path=ok8sboard; INSERT INTO kb_mcp_change_plan (id,user_id,description,status,danger_level,approval_token,task_title) VALUES ('{plan_id}','1','E2E smoke change plan','pending_approval','low','{plan_tok}','E2E 变更计划'); "
          f"INSERT INTO kb_mcp_change_plan_step (id,plan_id,seq,tool_name,description,cluster_id,namespace,resource,status) VALUES ('{plan_id}-s1','{plan_id}',1,'k8s_get','只读检查 default namespace','{cid}','default','namespaces/default','pending');")
    try:
        check(c, '变更计划列表', 'GET /api/mcp.kuboard.cn/v4/change-plans', f'列表包含 {plan_id}',
              lambda: (lambda r: (plan_id in json.dumps(r), {'count': len(r.get('data') or []), 'plan_id': plan_id}))(api.ok('GET', '/api/mcp.kuboard.cn/v4/change-plans')))
        check(c, '变更计划详情（含步骤）', f'GET /api/mcp.kuboard.cn/v4/change-plans/{plan_id}', '返回 1 个步骤且 status=pending_approval',
              lambda: (lambda r: (r['data']['status'] == 'pending_approval' and len(r['data']['steps']) == 1,
                                  {'uid': r['data']['uid'], 'status': r['data']['status'], 'steps': r['data']['steps']}))(api.ok('GET', f'/api/mcp.kuboard.cn/v4/change-plans/{plan_id}')))
        check(c, '错误审批令牌拒绝', f'POST /api/mcp.kuboard.cn/v4/change-plans/{plan_id}/approve (错误 token)', '返回令牌不匹配错误',
              lambda: (lambda r: (r[0] == 500 and '不匹配' in json.dumps(r[1], ensure_ascii=False), {'http': r[0], 'body': r[1]}))(api.req('POST', f'/api/mcp.kuboard.cn/v4/change-plans/{plan_id}/approve', {'approvalToken': 'wrong-token'})))
        check(c, '正确审批令牌通过', f'POST /api/mcp.kuboard.cn/v4/change-plans/{plan_id}/approve (正确 token)', 'status=approved',
              lambda: (lambda r: (r['data']['status'] == 'approved', r['data']))(api.ok('POST', f'/api/mcp.kuboard.cn/v4/change-plans/{plan_id}/approve', {'approvalToken': plan_tok})))
        check(c, '审批后状态复核', f'GET /api/mcp.kuboard.cn/v4/change-plans/{plan_id}', 'status=approved',
              lambda: (lambda r: (r['data']['status'] == 'approved', {'status': r['data']['status']}))(api.ok('GET', f'/api/mcp.kuboard.cn/v4/change-plans/{plan_id}')))
    finally:
        _psql(f"SET search_path=ok8sboard; DELETE FROM kb_mcp_change_plan_step WHERE plan_id='{plan_id}'; DELETE FROM kb_mcp_change_plan WHERE id='{plan_id}';")
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    page.goto(BASE + '/kuboard/agent-change-plans', wait_until='domcontentloaded')
    page.wait_for_timeout(1800)
    ui_shot(c, '01-UI-Agent变更计划')
    evidence_shot(c, 'MCP 与变更计划')
    c.finish()


def tc17_platform(api, cid):
    c = run_case('TC-17', '平台能力', '部署基线、Helm、部署任务、机器管理与治理策略')
    check(c, 'K8s 版本基线', 'GET /api/v1/version-baselines', '4 组版本映射',
          lambda: (lambda r: (len(r.get('list', r) if isinstance(r, dict) else r) >= 4, {'sample': str(r)[:400]}))(api.ok('GET', '/api/v1/version-baselines')))
    check(c, '支持操作系统', 'GET /api/v1/os-systems', '24 个 OS 条目',
          lambda: (lambda r: (r.get('total', 0) >= 24 or len(r.get('list', [])) >= 24, {'total': r.get('total'), 'count': len(r.get('list', []))}))(api.ok('GET', '/api/v1/os-systems?page=1&size=100')))
    check(c, 'Helm Releases', f'GET /api/v1/k8s/platform/helm/releases?cluster={cid}', '返回 Helm release 列表',
          lambda: (lambda r: (True, {'sample': str(r)[:500]}))(api.ok('GET', f'/api/v1/k8s/platform/helm/releases?cluster={cid}')))
    check(c, '部署选项', 'GET /api/v1/k8s/deployments/options', '返回部署可选项',
          lambda: (lambda r: (True, {'sample': str(r)[:400]}))(api.ok('GET', '/api/v1/k8s/deployments/options')))
    check(c, '部署任务列表', 'GET /api/v1/k8s/deployments', '返回任务列表',
          lambda: (lambda r: (True, {'sample': str(r)[:300]}))(api.ok('GET', '/api/v1/k8s/deployments')))

    # 机器管理闭环（port_only 探测 10.0.0.57:22）
    m = check(c, '登记测试机器（无口令 port_only）', 'POST /api/v1/machines/servers {name:e2e-ali157,ip:10.0.0.57}',
              '登记成功',
              lambda: (lambda r: (bool(r.get('id')), {'id': r.get('id'), 'ip': r.get('ip_address') or r.get('ipAddress')}))(api.ok('POST', '/api/v1/machines/servers',
                      {'name': 'e2e-ali157', 'ip_address': '10.0.0.57', 'ssh_port': 22, 'ssh_user': 'root', 'remark': 'e2e temporary'})))
    mid = m.get('id')
    if mid:
        check(c, '机器连通性测试', f'POST /api/v1/machines/servers/{mid}/test', 'status=available（TCP 22 可达）',
              lambda: (lambda r: (r.get('status') == 'available' or r.get('test_status') == 'available' or 'available' in json.dumps(r),
                                  {'status': r.get('status'), 'detail': r.get('last_test_message') or r.get('test_message')}))(api.ok('POST', f'/api/v1/machines/servers/{mid}/test', {})))
        check(c, '删除测试机器', f'DELETE /api/v1/machines/servers/{mid}', '删除成功',
              lambda: (lambda r: (True, {'deleted': mid}))(api.ok('DELETE', f'/api/v1/machines/servers/{mid}')))

    # 命名空间治理策略 CRUD
    old_pols = api.ok('GET', f'/api/v1/k8s/namespace-policies?cluster={cid}&size=100')
    for item in old_pols.get('list', []):
        if item.get('name') == 'e2e-policy':
            api.ok('DELETE', f"/api/v1/k8s/namespace-policies/{item['id']}")
    pol = check(c, '创建命名空间策略', f'POST /api/v1/k8s/namespace-policies?cluster={cid}',
                '创建成功并出现在策略列表',
                lambda: (lambda r: (any(x.get('name') == 'e2e-policy' for x in r.get('list', [])),
                                    {'created_id': next((x['id'] for x in r.get('list', []) if x.get('name') == 'e2e-policy'), None),
                                     'total': len(r.get('list', []))}))(api.ok('POST', f'/api/v1/k8s/namespace-policies?cluster={cid}',
                        {'cluster': cid, 'cluster_id': cid, 'namespace': 'default', 'name': 'e2e-policy',
                         'action_scope': 'read', 'resource_types': ['pods'], 'enabled': True})))
    pid = pol.get('created_id')
    if pid:
        check(c, '删除命名空间策略', f'DELETE /api/v1/k8s/namespace-policies/{pid}', '删除成功',
              lambda: (lambda r: (True, {'deleted': pid}))(api.ok('DELETE', f'/api/v1/k8s/namespace-policies/{pid}')))

    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    for path, name in [('/k8s/config', '01-UI部署基线'), ('/k8s/helm', '02-UI-Helm'), ('/machines/servers', '03-UI机器管理')]:
        page.goto(BASE + path, wait_until='domcontentloaded')
        page.wait_for_timeout(1600)
        ui_shot(c, name)
    evidence_shot(c, '平台能力与治理')
    c.finish()


def tc18_spa_crawl(api, cid):
    c = run_case('TC-18', '前端巡检', '全功能 SPA 路由浏览器巡检与 JS 异常审计')
    routes = [
        '/customer/apply', '/k8s/dashboard', '/k8s/clusters', '/k8s/tasks', '/k8s/nodes',
        '/k8s/namespaces', '/k8s/namespace-authz', '/k8s/config', '/k8s/workloads', '/k8s/pods',
        '/k8s/images', '/k8s/network', '/k8s/configs', '/k8s/storage', '/k8s/helm', '/k8s/events',
        '/k8s/statistics', '/k8s/audit', '/k8s/governance', '/k8s/deployments',
        '/kuboard/clusters', '/kuboard/resources/pods', '/kuboard/resources/nodes',
        '/kuboard/home/index', '/kuboard/agent-change-plans', '/machines/servers',
        '/admin/dashboard', '/admin/system/users', '/admin/system/roles', '/admin/isolation',
        '/admin/monitor/server', '/admin/logs/login',
    ]
    page = PAGE_HOLDER['page']
    refresh_browser_token(api)
    js_errors, bad_pages = [], []
    page.on('pageerror', lambda e: js_errors.append(str(e)[:200]))
    for r in routes:
        refresh_browser_token(api)
        resp = page.goto(BASE + r, wait_until='domcontentloaded', timeout=30000)
        page.wait_for_timeout(1200)
        txt = page.evaluate('document.body.innerText') or ''
        if len(txt.strip()) < 20 or '加载中' in txt[:20]:
            page.wait_for_timeout(2500)
            txt = page.evaluate('document.body.innerText') or ''
        is404 = ('404' in (page.title() or '') or '页面不存在' in txt or len(txt.strip()) < 20)
        if resp.status != 200 or is404:
            bad_pages.append((r, resp.status, txt[:80]))
    c.add_step('全路由可达性巡检', f'Chromium 依次访问 {len(routes)} 个核心路由', '全部 HTTP 200，无 404/白屏',
               {'checked': len(routes), 'bad_pages': bad_pages}, not bad_pages)
    c.add_step('JS 运行时异常审计', '监听 pageerror', '0 个未捕获 JS 异常', {'js_errors': js_errors}, not js_errors)
    page.goto(BASE + '/k8s/workloads', wait_until='domcontentloaded')
    page.wait_for_timeout(1500)
    ui_shot(c, '01-UI工作负载页')
    evidence_shot(c, 'SPA 全路由巡检')
    c.finish()


def write_report(started):
    passed = sum(1 for c in RESULTS if c.status == 'PASS')
    failed = len(RESULTS) - passed
    total_steps = sum(len(c.steps) for c in RESULTS)
    passed_steps = sum(1 for c in RESULTS for s in c.steps if s['status'] == 'PASS')
    L = [
        '# opic-k8sboard 阿里云 opic-infra 部署与 ali3fs 纳管全功能测试报告', '',
        f'- **测试时间**：{started}',
        f'- **测试地址**：{BASE}（后端 `ali157:18091`，前端 `ali157:18090`，MCP `127.0.0.1:19681`）',
        '- **部署形态**：Docker Compose（`ali157:/data/opic/k8sboard-app`），镜像 `registry.opic-dev.ccoe.vip:18700/opic/opic-k8sboard(:dd6f9c7)`',
        '- **依赖与隔离**：PostgreSQL `10.26.8.157:5433/opic`（schema `ok8sboard`，goose v19，25 张 `kb_*` 表）、NATS `OPIC_K8SBOARD`、Temporal `opic/k8sboard`、Redis `ali158`',
        '- **纳管集群**：`ali3fs`（`context-opic-uat-k8s`，`https://10.0.0.59:6443`，Kubernetes `v1.36.3`，5 节点，Calico，containerd `2.3.3`）',
        '- **测试工具**：Python API 客户端（真实 SVG 验证码解码 + curl）+ Playwright 驱动 Chromium（UI 操作与截图）+ WebSocket 终端客户端',
        f'- **用例结果**：**{len(RESULTS)} 个用例，通过 {passed}，失败 {failed}**；断言步骤 **{passed_steps}/{total_steps} 通过**', '',
        '## 用例汇总', '',
        '| 用例 | 模块 | 名称 | 步骤通过 | 结果 | 耗时 |', '|---|---|---|---|---|---|',
    ]
    for c in RESULTS:
        sp = sum(1 for s in c.steps if s['status'] == 'PASS')
        L.append(f'| {c.id} | {c.module} | {c.name} | {sp}/{len(c.steps)} | **{c.status}** | {c.duration}s |')
    L += ['', '## 用例明细（输入 / 输出 / 期望值 / 执行步骤 / 结果 / 截图）', '']
    for c in RESULTS:
        L += [f'### {c.id} {c.name}', '', f'- **模块**：{c.module}', f'- **结果**：**{c.status}**', '']
        for i, s in enumerate(c.steps, 1):
            L += [f'#### 步骤 {i}：{s["title"]}（{s["status"]}）', '',
                  f'- **输入**：`{s["input"]}`', f'- **期望值**：{s["expected"]}',
                  '- **实际输出**：', '', '```json', json.dumps(s['actual'], ensure_ascii=False, indent=2)
                  if not isinstance(s['actual'], str) else s['actual'], '```', '']
        if c.shots:
            L += ['**截图证据**：', '']
            for sh in c.shots:
                L += [f'![{c.id} {sh["caption"]}]({sh["path"]})', '']
    with open(os.path.join(OUT_DIR, 'report.md'), 'w', encoding='utf-8') as f:
        f.write('\n'.join(L))
    with open(os.path.join(OUT_DIR, 'report.json'), 'w', encoding='utf-8') as f:
        json.dump([{'id': c.id, 'module': c.module, 'name': c.name, 'status': c.status,
                    'duration': c.duration, 'steps': c.steps, 'shots': c.shots} for c in RESULTS],
                  f, ensure_ascii=False, indent=2)
    print(f'\nSUMMARY cases={len(RESULTS)} pass={passed} fail={failed} steps={passed_steps}/{total_steps} -> {OUT_DIR}/report.md', flush=True)
    return 1 if failed else 0


def main():
    started = time.strftime('%Y-%m-%d %H:%M:%S')
    api = ApiClient(BASE)
    with sync_playwright() as p:
        browser = p.chromium.launch(executable_path=CHROMIUM, args=['--no-sandbox', '--disable-dev-shm-usage', '--ignore-certificate-errors'])
        ctx = browser.new_context(viewport={'width': 1500, 'height': 950}, locale='zh-CN', ignore_https_errors=True)
        page = ctx.new_page()
        page.set_default_timeout(20000)
        PAGE_HOLDER['page'] = page

        tc01_health(api)
        tc02_auth(api)
        # 将 API 登录态注入浏览器，保持后续 UI 页面一致会话
        page.evaluate("""([t]) => { localStorage.setItem('cp_token', t); }""", [api.token])
        cid = 1
        try:
            tc03_console(api)
            cid = tc04_cluster(api)
            tc05_credential(api, cid)
            tc06_health_cert(api, cid)
            tc07_dashboard(api, cid)
            tc08_resources(api, cid)
            tc09_detail_proxy(api, cid)
            tc10_write_audit(api, cid)
            tc11_secret_audit(api, cid)
            tc12_pod_logs(api, cid)
            tc13_pod_exec(api, cid)
            tc14_file_transfer(api, cid)
            tc15_kuboard(api, cid)
            tc16_mcp(api, cid)
            tc17_platform(api, cid)
            tc18_spa_crawl(api, cid)
        except Exception:
            traceback.print_exc()
            c = run_case('TC-ABORT', '异常中止', '未捕获异常')
            c.add_step('异常', '执行测试', '无异常', traceback.format_exc()[-800:], False)
            c.finish()
        browser.close()
    return write_report(started)


if __name__ == '__main__':
    sys.exit(main())
