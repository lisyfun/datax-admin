import request from '@/utils/request';

export interface SecuritySettings {
  ssh_insecure_ignore_host_key: boolean;
  ssh_strict_host_key_checking: boolean;
  ssh_trust_on_first_use: boolean;
  kafka_insecure_skip_verify: boolean;
  redis_insecure_skip_verify: boolean;
  redis_allowed_hosts: string[];
  redis_allow_dangerous_commands: boolean;
  updated_by_name?: string;
  updated_at?: string;
}

export type SecuritySettingsInput = Omit<SecuritySettings, 'updated_by_name' | 'updated_at'>;

// 获取当前生效的安全设置（仅管理员）
export function getSecuritySettings() {
  return request.get<{ data: SecuritySettings }>('/system/security-settings');
}

// 更新安全设置，保存后立即生效
export function updateSecuritySettings(data: SecuritySettingsInput) {
  return request.put<{ data: SecuritySettings }>('/system/security-settings', data);
}
