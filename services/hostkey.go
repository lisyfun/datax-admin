package services

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"

	"datax-admin/config"
	"datax-admin/utils/logger"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

var knownHostsMu sync.Mutex

// hostKeyCallback 返回 SSH 主机密钥校验回调。
//
// 默认严格模式：只信任 known_hosts 中已记录的主机，未知主机一律拒绝，
// 防止中间人攻击。仅在显式设置 ssh.trust_on_first_use=true 时，
// 才会在首次连接未知主机时记录其密钥（TOFU）。
// 只有「系统管理 → 安全设置」中显式开启「跳过主机密钥校验」时才完全跳过。
func hostKeyCallback() (ssh.HostKeyCallback, error) {
	sshConfig := config.GlobalConfig.SSH
	// 安全开关以数据库中的动态配置为准（保存后立即生效），
	// known_hosts 路径属于部署路径，仍由配置文件决定。
	security := GetSecuritySettingsService().Get()
	if security.SSHInsecureIgnoreHostKey {
		logger.Warn("SSH 主机密钥校验已禁用（安全设置中已开启 insecure_ignore_host_key），存在中间人攻击风险")
		// #nosec G106 -- 由安全设置显式开启，默认关闭，仅限测试环境
		return ssh.InsecureIgnoreHostKey(), nil
	}

	path := sshConfig.KnownHostsPath
	if path == "" {
		// 默认放在 data 目录下，便于容器通过 /app/data 卷持久化；
		// 使用 ~/.ssh 时容器重建后已信任的主机密钥会丢失。
		path = filepath.Join("data", "known_hosts")
	}

	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, fmt.Errorf("创建 known_hosts 目录失败: %w", err)
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		// #nosec G304 -- 路径来自 ssh.known_hosts_path 配置或默认的 data/known_hosts
		f, createErr := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0600)
		if createErr != nil {
			return nil, fmt.Errorf("创建 known_hosts 失败: %w", createErr)
		}
		_ = f.Close()
	}

	verify, err := knownhosts.New(path)
	if err != nil {
		return nil, fmt.Errorf("加载 known_hosts 失败: %w", err)
	}

	strict := security.SSHStrictHostKeyChecking
	trustOnFirstUse := security.SSHTrustOnFirstUse

	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		verifyErr := verify(hostname, remote, key)
		if verifyErr == nil {
			return nil
		}

		var keyErr *knownhosts.KeyError
		if errors.As(verifyErr, &keyErr) && len(keyErr.Want) == 0 {
			// known_hosts 中没有该主机。
			if trustOnFirstUse {
				if err := recordHostKey(path, hostname, key); err != nil {
					return err
				}
				logger.Warn("首次连接主机 %s，已按 trust_on_first_use 记录主机密钥", hostname)
				return nil
			}
			if strict {
				return fmt.Errorf("未知的 SSH 主机 %s：默认严格模式拒绝连接。"+
					"请先将主机密钥加入 %s，或在确需自动化纳管时设置 ssh.trust_on_first_use=true", hostname, path)
			}
			// 非严格模式：仍然放行，但不记录密钥（无法防御后续中间人攻击）。
			logger.Warn("非严格模式下放行未知 SSH 主机 %s（未记录主机密钥，存在中间人攻击风险）", hostname)
			return nil
		}

		// 已记录的主机密钥发生变化，可能是中间人攻击，一律拒绝。
		return fmt.Errorf("SSH 主机密钥校验失败（主机密钥与 %s 记录不一致，可能存在中间人攻击）: %w", path, verifyErr)
	}, nil
}

// recordHostKey 将主机密钥追加写入 known_hosts（权限 0600）。
func recordHostKey(path, hostname string, key ssh.PublicKey) error {
	knownHostsMu.Lock()
	defer knownHostsMu.Unlock()

	// #nosec G304 -- 同上，known_hosts 路径由服务端配置决定
	f, openErr := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if openErr != nil {
		return fmt.Errorf("记录主机密钥失败: %w", openErr)
	}
	defer f.Close()

	line := knownhosts.Line([]string{knownhosts.Normalize(hostname)}, key)
	if _, writeErr := f.WriteString(line + "\n"); writeErr != nil {
		return fmt.Errorf("记录主机密钥失败: %w", writeErr)
	}
	return nil
}
