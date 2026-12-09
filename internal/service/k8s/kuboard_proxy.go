// Package k8s —— Kuboard V4 透明代理服务（差异 C003 的关闭实现）。
//
// 参照实现的 /k8s-api/{clusterId}/** 是一个逐字透传的反向代理：
// method / path / query / body / Content-Type 全部转发到 K8s API Server，
// 响应状态码与 body 原样回传。移植侧复用 resource_client.go 的 kubeconfig/mTLS
// 接缝，因此认证、错误分类与参照站同口径；不引入 client-go。
//
// 除通用代理外，本文件还实现容器文件读写：参照站的 /k8s-upload 与
// /k8s-download 通过 Pod exec 子资源在容器内执行 tar，以 stdin/stdout 流
// 搬运文件；移植侧复用 exec_client.go 的 WebSocket v4.channel.k8s.io 客户端。
package k8s

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"
)

// KuboardAPIProxyResult 是透明代理的结果，直接映射为 HTTP 响应。
type KuboardAPIProxyResult struct {
	Status      int
	ContentType string
	Body        []byte
}

// validateProxyPath 防止代理路径绕出 K8s API 根：必须以 /api 或 /apis 开头，
// 拒绝 .. 段、控制字符与 scheme 注入。参照站只代理 K8s API，不接受任意 URL。
func validateProxyPath(p string) error {
	if !strings.HasPrefix(p, "/api/") && !strings.HasPrefix(p, "/apis/") && p != "/api" && p != "/apis" {
		return errors.New("代理路径必须以 /api 或 /apis 开头")
	}
	if strings.ContainsAny(p, "\x00\r\n\\") {
		return errors.New("代理路径包含非法字符")
	}
	if strings.Contains(p, "://") {
		return errors.New("代理路径不接受绝对 URL")
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return errors.New("代理路径不允许目录回溯")
		}
	}
	return nil
}

// kuboardProxyContentType 收敛写入类请求的 Content-Type。参照站允许
// application/json 与 application/yaml(YAML apply)；K8s API Server 依此决定解码器。
func kuboardProxyContentType(ct string, method string) string {
	ct = strings.TrimSpace(ct)
	if ct == "" {
		return ""
	}
	// 只保留 media type，去掉 charset/boundary 之外无关参数；charset 保留以便 K8s 正确解码。
	if i := strings.IndexByte(ct, ';'); i > 0 {
		base := strings.TrimSpace(ct[:i])
		params := strings.TrimSpace(ct[i+1:])
		if strings.HasPrefix(strings.ToLower(params), "charset=") {
			return base + "; " + params
		}
		return base
	}
	_ = method
	return ct
}

// KuboardAPIProxy 执行一次 K8s API 透明代理。path 已经过 Gin 路由拼接，
// rawQuery 逐字透传（K8s 的 dryRun/gracePeriodSeconds/labelSelector 等参数不能丢）。
func KuboardAPIProxy(clusterID int64, method, apiPath, rawQuery, contentType string, body []byte) (*KuboardAPIProxyResult, error) {
	if err := validateProxyPath(apiPath); err != nil {
		return nil, err
	}
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return nil, err
	}
	resp, err := r.doRaw(method, apiPath, rawQuery, kuboardProxyContentType(contentType, method), body)
	if err != nil {
		return nil, err
	}
	return &KuboardAPIProxyResult{
		Status:      resp.Status,
		ContentType: resp.Header.Get("Content-Type"),
		Body:        resp.Body,
	}, nil
}

// podFileCommand 生成容器内 tar 命令。参照站用 tar 读写文件，避免 shell 注入：
// path 作为独立 argv 元素传入，单引号由 exec query 编码，不经过 shell 解析。
func podFileCommand(upload bool, remotePath, container string) ([]string, error) {
	remotePath = strings.TrimSpace(remotePath)
	if remotePath == "" || strings.ContainsAny(remotePath, "\x00\r\n") {
		return nil, errors.New("容器文件路径不合法")
	}
	if upload {
		// 上传到目录：tar xf - -C <dir>；path 为目标目录。
		return []string{"tar", "xf", "-", "-C", path.Clean(remotePath)}, nil
	}
	// 下载：tar cf - <path>；path 为容器内文件或目录。
	return []string{"tar", "cf", "-", path.Clean(remotePath)}, nil
}

// resolvePodFileContainer 在 container 缺省时取 Pod 第一个容器，与参照站一致。
func resolvePodFileContainer(clusterID int64, namespace, pod, container string) (string, error) {
	if strings.TrimSpace(container) != "" {
		return container, nil
	}
	var obj map[string]any
	r, err := newK8sRESTForCluster(clusterID)
	if err != nil {
		return "", err
	}
	p := fmt.Sprintf("/api/v1/namespaces/%s/pods/%s", url.PathEscape(namespace), url.PathEscape(pod))
	if err := r.do("GET", p, nil, &obj); err != nil {
		return "", err
	}
	containers := jarr(jmap(obj["spec"]), "containers")
	if len(containers) == 0 {
		return "", errors.New("Pod 没有可用的容器")
	}
	return jstr(jmap(containers[0]), "name"), nil
}

// PodFileUpload 把 tar 流写入容器内目录。返回 tar 执行结束的 status 消息。
func PodFileUpload(clusterID int64, namespace, pod, container, remotePath string, offset int64, reader io.Reader) (string, error) {
	ns, podName := strings.TrimSpace(namespace), strings.TrimSpace(pod)
	if ns == "" || podName == "" {
		return "", errors.New("namespace 与 pod 不能为空")
	}
	container, err := resolvePodFileContainer(clusterID, ns, podName, container)
	if err != nil {
		return "", err
	}
	command, err := podFileCommand(true, remotePath, container)
	if err != nil {
		return "", err
	}
	conn, err := DialPodExecCommand(clusterID, ns, podName, container, command)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	// offset 用于断点续传：参照站以 resumePath 记录进度，tar 本身不做 seek，
	// 因此这里把前置字节丢弃后再写入，保持"从 offset 处开始"的可观察行为。
	if offset > 0 {
		if _, err := io.CopyN(io.Discard, reader, offset); err != nil {
			return "", fmt.Errorf("跳过 offset 字节失败：%w", err)
		}
	}
	buf := make([]byte, 32<<10)
	for {
		n, readErr := reader.Read(buf)
		if n > 0 {
			if err := conn.SendStdin(buf[:n]); err != nil {
				return "", err
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", readErr
		}
	}
	// v4 exec 子协议无按流关闭信号：发送 WebSocket 关闭帧后服务端会把
	// stdin 管道关闭，tar 才能看到 EOF 完成解包。缺少这一步会永久挂起。
	conn.SendClose()
	return drainExecStatus(conn)
}

// PodFileDownload 从容器内读取 tar 流。返回字节流与结束状态。
func PodFileDownload(clusterID int64, namespace, pod, container, remotePath string) ([]byte, string, error) {
	ns, podName := strings.TrimSpace(namespace), strings.TrimSpace(pod)
	if ns == "" || podName == "" {
		return nil, "", errors.New("namespace 与 pod 不能为空")
	}
	container, err := resolvePodFileContainer(clusterID, ns, podName, container)
	if err != nil {
		return nil, "", err
	}
	command, err := podFileCommand(false, remotePath, container)
	if err != nil {
		return nil, "", err
	}
	conn, err := DialPodExecCommand(clusterID, ns, podName, container, command)
	if err != nil {
		return nil, "", err
	}
	defer conn.Close()

	var out bytes.Buffer
	for {
		msg, err := conn.ReadMessage()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, "", err
		}
		switch msg.Channel {
		case ChanStdout:
			out.Write(msg.Payload)
		case ChanStderr:
			// stderr 不混入 tar 字节流，避免污染下载文件。
		case ChanStatus:
			return out.Bytes(), StatusMessage(msg.Payload), nil
		}
	}
	return out.Bytes(), "", nil
}

// drainExecStatus 读到 status 通道并判断成功与否（写入类命令无 stdout 输出）。
func drainExecStatus(conn *ExecConn) (string, error) {
	for {
		msg, err := conn.ReadMessage()
		if err != nil {
			if err == io.EOF {
				return "", nil
			}
			return "", err
		}
		if msg.Channel == ChanStatus {
			if !StatusIsSuccess(msg.Payload) {
				return StatusMessage(msg.Payload), errors.New(StatusMessage(msg.Payload))
			}
			return StatusMessage(msg.Payload), nil
		}
	}
}
