package remote

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// SSHTarget describes the credentials and endpoint of a guest VM reachable over
// OpenSSH. Password and Passphrase are provided in memory only; callers are
// responsible for decrypting them from persistent storage.
type SSHTarget struct {
	Host       string
	Port       int
	Username   string
	Password   string
	KeyPath    string
	Passphrase string
	Timeout    time.Duration
}

// IsExitError reports whether err is a remote command's non-zero exit status
// (as opposed to a connection or authentication failure).
func IsExitError(err error) bool {
	var exitErr *ssh.ExitError
	return errors.As(err, &exitErr)
}

// RunSSH starts a short-lived SSH session, runs command, and returns its
// combined stdout/stderr. A fresh connection is used for each call so that
// credentials are never cached in process memory longer than necessary.
func RunSSH(ctx context.Context, target SSHTarget, command string) (string, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", fmt.Errorf("missing remote command")
	}
	target.Host = strings.TrimSpace(target.Host)
	target.Username = strings.TrimSpace(target.Username)
	if target.Host == "" {
		return "", fmt.Errorf("服务器连接地址未配置")
	}
	if target.Username == "" {
		return "", fmt.Errorf("服务器登录用户名未配置")
	}
	if target.Port <= 0 {
		target.Port = 22
	}
	if target.Timeout <= 0 {
		target.Timeout = 15 * time.Second
	}

	authMethods := make([]ssh.AuthMethod, 0, 2)
	if target.Password != "" {
		authMethods = append(authMethods, ssh.Password(target.Password))
	}
	if strings.TrimSpace(target.KeyPath) != "" {
		keyPath := expandHome(strings.TrimSpace(target.KeyPath))
		keyData, err := os.ReadFile(keyPath)
		if err != nil {
			return "", fmt.Errorf("读取 SSH 私钥失败: %w", err)
		}
		signer, err := ssh.ParsePrivateKey(keyData)
		if err != nil && target.Passphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase(keyData, []byte(target.Passphrase))
		}
		if err != nil {
			return "", fmt.Errorf("解析 SSH 私钥失败: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	}
	if len(authMethods) == 0 {
		return "", fmt.Errorf("请配置 SSH 密码或私钥")
	}

	address := net.JoinHostPort(target.Host, strconv.Itoa(target.Port))
	clientConfig := &ssh.ClientConfig{
		User:            target.Username,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         target.Timeout,
	}

	dialer := &net.Dialer{Timeout: target.Timeout}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return "", err
	}
	clientConn, channels, requests, err := ssh.NewClientConn(conn, address, clientConfig)
	if err != nil {
		_ = conn.Close()
		return "", err
	}
	client := ssh.NewClient(clientConn, channels, requests)
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	var output bytes.Buffer
	session.Stdout = &output
	session.Stderr = &output

	done := make(chan error, 1)
	go func() {
		done <- session.Run(command)
	}()

	select {
	case <-ctx.Done():
		_ = session.Close()
		return strings.TrimSpace(output.String()), ctx.Err()
	case err := <-done:
		return strings.TrimSpace(output.String()), err
	}
}

func expandHome(path string) string {
	if path == "~" {
		if home, err := os.UserHomeDir(); err == nil {
			return home
		}
		return path
	}
	if strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	return path
}
