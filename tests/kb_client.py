#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""opic-k8sboard API 测试客户端（真实验证码点阵解码 + curl 传输）。"""
import base64
import json
import os
import re
import subprocess
import tempfile
import time
import urllib.parse

GLYPHS = {
    '2': "01110,10001,00001,00010,00100,01000,11111",
    '3': "11110,00001,00001,01110,00001,00001,11110",
    '4': "00010,00110,01010,10010,11111,00010,00010",
    '5': "11111,10000,11110,00001,00001,10001,01110",
    '6': "00110,01000,10000,11110,10001,10001,01110",
    '7': "11111,00001,00010,00100,01000,01000,01000",
    '8': "01110,10001,10001,01110,10001,10001,01110",
    '9': "01110,10001,10001,01111,00001,00010,01100",
    'A': "01110,10001,10001,11111,10001,10001,10001",
    'B': "11110,10001,10001,11110,10001,10001,11110",
    'C': "01110,10001,10000,10000,10000,10001,01110",
    'D': "11110,10001,10001,10001,10001,10001,11110",
    'E': "11111,10000,10000,11110,10000,10000,11111",
    'F': "11111,10000,10000,11110,10000,10000,10000",
    'G': "01110,10001,10000,10111,10001,10001,01111",
    'H': "10001,10001,10001,11111,10001,10001,10001",
    'J': "00111,00010,00010,00010,00010,10010,01100",
    'K': "10001,10010,10100,11000,10100,10010,10001",
    'M': "10001,11011,10101,10101,10001,10001,10001",
    'N': "10001,10001,11001,10101,10011,10001,10001",
    'P': "11110,10001,10001,11110,10000,10000,10000",
    'Q': "01110,10001,10001,10001,10101,10010,01101",
    'R': "11110,10001,10001,11110,10100,10010,10001",
    'S': "01111,10000,10000,01110,00001,00001,11110",
    'T': "11111,00100,00100,00100,00100,00100,00100",
    'U': "10001,10001,10001,10001,10001,10001,01110",
    'V': "10001,10001,10001,10001,10001,01010,00100",
    'W': "10001,10001,10001,10101,10101,11011,10001",
    'X': "10001,10001,01010,00100,01010,10001,10001",
    'Y': "10001,10001,01010,00100,00100,00100,00100",
    'Z': "11111,00001,00010,00100,01000,10000,11111",
    '?': "01110,10001,00001,00110,00100,00000,00100",
}
GLYPH_LOOKUP = {v: k for k, v in GLYPHS.items()}

UA = 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36'


def decode_captcha_svg(svg_text):
    """从 <g transform="rotate(rot cx cy)" ...><path d="M..."/></g> 还原 5x7 点阵并匹配字形。"""
    out = []
    for g in re.findall(r'<g\b[^>]*>\s*<path\s+d="([^"]+)"', svg_text):
        pts = set()
        min_x, min_y = 10**9, 10**9
        for m in re.finditer(r'M(-?\d+)\s+(-?\d+)h(-?\d+)v(-?\d+)h(-?\d+)z', g):
            x, y, w, h, nw = map(int, m.groups())
            for dx in range(0, w, 3):
                for dy in range(0, h, 3):
                    px, py = x + dx, y + dy
                    pts.add((px, py))
                    min_x, min_y = min(min_x, px), min(min_y, py)
        rows = []
        for r in range(7):
            rows.append(''.join('1' if (min_x + c * 3, min_y + r * 3) in pts else '0' for c in range(5)))
        key = ','.join(rows)
        out.append(GLYPH_LOOKUP.get(key, '?'))
    return ''.join(out)


class ApiClient:
    def __init__(self, base='https://k8sboard.opic-dev.ccoe.vip', token=None):
        self.base = base.rstrip('/')
        self.token = token
        self.last_exchange = {}

    def req(self, method, path, body=None, raw=False, extra_headers=None, timeout=30):
        url = self.base + path
        cmd = ['curl', '-ksS', '-L', '--connect-timeout', '10', '--max-time', str(timeout),
               '-X', method.upper(), '-A', UA, '-w', '\n__HTTP_CODE__%{http_code}']
        if self.token:
            cmd += ['-H', 'Authorization: Bearer ' + self.token]
        if extra_headers:
            for k, v in extra_headers.items():
                cmd += ['-H', f'{k}: {v}']
        tmp_in = None
        if body is not None:
            if isinstance(body, (dict, list)):
                payload = json.dumps(body, ensure_ascii=False)
                cmd += ['-H', 'Content-Type: application/json']
            else:
                payload = body
            fd, tmp_in = tempfile.mkstemp(prefix='kb-req-')
            if isinstance(payload, bytes):
                with os.fdopen(fd, 'wb') as f:
                    f.write(payload)
            else:
                with os.fdopen(fd, 'w', encoding='utf-8') as f:
                    f.write(payload)
            cmd += ['--data-binary', '@' + tmp_in]
        cmd.append(url)
        try:
            for attempt in range(3):
                p = subprocess.run(cmd, capture_output=True, text=True, timeout=timeout + 10)
                out = p.stdout
                if '\n__HTTP_CODE__' in out:
                    text, code_s = out.rsplit('\n__HTTP_CODE__', 1)
                    code = int(code_s.strip() or 0)
                    break
                last_err = p.stderr.strip()
                time.sleep(2 * (attempt + 1))
            else:
                raise RuntimeError(f'curl failed: {last_err}')
        finally:
            if tmp_in:
                try:
                    os.unlink(tmp_in)
                except OSError:
                    pass
        try:
            data = json.loads(text)
        except Exception:
            data = text
        self.last_exchange = {'method': method.upper(), 'url': url, 'status': code,
                              'request': body if not raw else '<raw>', 'response': data}
        return code, data

    def login(self, username='admin', password='admin123'):
        code, cap = self.req('GET', '/api/auth/captcha')
        cid = cap['data']['captcha_id']
        svg = base64.b64decode(cap['data']['image'].split(',', 1)[1]).decode('utf-8')
        ans = decode_captcha_svg(svg)
        res = {}
        for attempt in range(3):
            code, res = self.req('POST', '/api/auth/login', {
                'username': username, 'password': password,
                'captcha_id': cid, 'captcha_code': ans,
            })
            ri = res.get('returnInfo', {})
            if ri.get('returnCode') == 'SUC0000':
                break
            # 底层 pg-ro 抖动导致 GetUserByUsername 瞬态失败时退避重试
            if ri.get('errorMsg') == '用户名或密码错误' and attempt < 2:
                time.sleep(2)
                _, cap = self.req('GET', '/api/auth/captcha')
                cid = cap['data']['captcha_id']
                ans = decode_captcha_svg(base64.b64decode(cap['data']['image'].split(',', 1)[1]).decode('utf-8'))
                continue
            raise RuntimeError(f'login failed: {res}')
        self.token = res['data']['token']
        return res['data'], ans

    def ok(self, method, path, body=None, timeout=30):
        code, res = self.req(method, path, body=body, timeout=timeout)
        if code == 401 and self.token:
            # 连接池瞬态 DB 抖动会被 fail-closed 映射为 SYS9101；重登一次再重试一次
            try:
                self.login()
                code, res = self.req(method, path, body=body, timeout=timeout)
            except Exception:
                pass
        if not (200 <= code < 300):
            raise RuntimeError(f'HTTP {code}: {res}')
        if isinstance(res, dict) and 'returnInfo' in res:
            ri = res['returnInfo']
            if ri.get('returnCode') != 'SUC0000':
                raise RuntimeError(f"API error {ri.get('returnCode')}: {ri.get('errorMsg')}")
            return res.get('data')
        return res


if __name__ == '__main__':
    c = ApiClient()
    payload, ans = c.login()
    print('LOGIN_OK captcha=', ans, 'user=', payload.get('user', {}).get('username'))
    print('PERMS_COUNT=', len(payload.get('permissions') or []))
