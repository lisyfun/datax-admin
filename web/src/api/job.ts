import type { AxiosResponse } from 'axios';
import request from '@/utils/request';
import type {
  Job,
  JobType,
  JobStatus,
  ShellInterpreter,
  JobShellParams,
  JobHTTPParams,
  JobDataXParams,
  CreateJobRequest,
  UpdateJobRequest,
  JobListRequest,
  JobListResponse,
  JobHistory,
  JobHistoryListRequest,
  JobHistoryListResponse,
} from './types';

import type {
  ShellSecurityPolicy,
  ShellSecurityPolicyInput,
  ShellPolicyValidateRequest,
  ShellPolicyValidateResult,
} from '@/types/job';

export type {
  Job,
  JobType,
  JobStatus,
  ShellInterpreter,
  JobShellParams,
  JobHTTPParams,
  JobDataXParams,
  CreateJobRequest,
  UpdateJobRequest,
  JobListRequest,
  JobListResponse,
  JobHistory,
  JobHistoryListRequest,
  JobHistoryListResponse,
  ShellSecurityPolicy,
  ShellSecurityPolicyInput,
  ShellPolicyValidateRequest,
  ShellPolicyValidateResult,
};

// 获取任务列表
export function getJobList(params: JobListRequest): Promise<AxiosResponse<JobListResponse>> {
  return request.get('/jobs', { params });
}

// 获取任务详情（参数是否可见取决于 job.list.params 权限）
export function getJobDetail(id: number): Promise<AxiosResponse<Job>> {
  return request.get(`/jobs/detail/${id}`);
}

// 创建任务
export function createJob(data: CreateJobRequest): Promise<AxiosResponse<Job>> {
  console.log(data);
  return request.post('/jobs', data);
}

// 更新任务
export function updateJob(id: number, data: UpdateJobRequest): Promise<AxiosResponse<Job>> {
  return request.put(`/jobs/${id}`, data);
}

// 删除任务
export function deleteJob(id: number): Promise<AxiosResponse<void>> {
  return request.delete(`/jobs/${id}`);
}

// 启动任务
export function startJob(id: number): Promise<AxiosResponse<void>> {
  return request.post(`/jobs/${id}/start`);
}

// 停止任务
export function stopJob(id: number): Promise<AxiosResponse<void>> {
  return request.post(`/jobs/${id}/stop`);
}

// 执行一次任务
export function executeJob(id: number): Promise<AxiosResponse<void>> {
  return request.post(`/jobs/${id}/execute`);
}

// 批量执行任务
export function executeJobs(ids: number[]): Promise<AxiosResponse<void>> {
  return request.post('/jobs/execute', { ids });
}

// 获取任务执行历史
export function getJobHistoryList(params: JobHistoryListRequest): Promise<AxiosResponse<JobHistoryListResponse>> {
  return request.get('/jobs/history', { params });
}

// 获取任务执行历史详情
export function getJobHistoryDetail(id: number): Promise<AxiosResponse<JobHistory>> {
  return request.get(`/jobs/history/${id}`);
}

// 清理任务历史
export function cleanJobHistory(days: number): Promise<AxiosResponse<void>> {
  return request.post('/jobs/history/clean', { days });
}

// 停止正在执行的任务实例
export function cancelJobHistory(id: number): Promise<AxiosResponse<void>> {
  return request.post(`/jobs/history/${id}/cancel`);
}

// 获取任务执行日志 SSE 流地址
export function getJobHistoryStreamUrl(id: number): string {
  const base = (import.meta.env.VITE_API_BASE_URL || '/datax/api/v1').replace(/\/$/, '');
  return `${base}/jobs/history/${id}/stream`;
}

// 获取 Shell 任务安全策略
export function getShellPolicy(): Promise<AxiosResponse<{ data: ShellSecurityPolicy }>> {
  return request.get('/jobs/shell-policy');
}

// 更新 Shell 任务安全策略（仅管理员）
export function updateShellPolicy(
  data: ShellSecurityPolicyInput,
): Promise<AxiosResponse<{ data: ShellSecurityPolicy }>> {
  return request.put('/jobs/shell-policy', data);
}

// 预检 Shell 脚本是否符合 AST 安全策略
export function validateShellScript(
  data: ShellPolicyValidateRequest,
): Promise<AxiosResponse<{ data: ShellPolicyValidateResult }>> {
  return request.post('/jobs/shell-policy/validate', data);
}

