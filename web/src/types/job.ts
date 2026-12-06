import type { ShellInterpreter } from '@/api/types';

export type { ShellInterpreter };

export interface ShellSecurityPolicyInput {
  enabled: boolean;
  allowed_interpreters: ShellInterpreter[];
  allowed_commands: string[];
  blocked_commands: string[];
  allowed_work_dirs: string[];
  block_command_subst: boolean;
  block_pipe: boolean;
  block_redirect: boolean;
  max_script_length: number;
}

export interface ShellSecurityPolicy extends ShellSecurityPolicyInput {
  updated_by_name?: string;
  updated_at?: string;
}

export interface ShellPolicyValidateRequest {
  interpreter: ShellInterpreter | string;
  command: string;
  work_dir?: string;
  policy?: ShellSecurityPolicyInput;
}

export interface ShellPolicyValidateResult {
  allowed: boolean;
  reason: string;
  extracted_commands: string[];
  warnings: string[];
}
