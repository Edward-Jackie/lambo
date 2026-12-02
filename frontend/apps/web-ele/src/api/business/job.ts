import { requestClient } from '#/api/request';

export interface JobSpec {
  name: string;
  task: string;
  schedule: string;
}
export interface Job extends JobSpec {
  id: number;
  enabled: boolean;
  nextRun: number;
}
export interface JobRun {
  id: number;
  jobId: number;
  name: string;
  task: string;
  source: string;
  actorId: number;
  startedAt: number;
  finishedAt: number;
  success: boolean;
  message: string;
}
interface Page<T> {
  items: T[];
  total: number;
}
const base = '/api/system/jobs';

export const jobsApi = {
  list: (params: {
    page: number;
    pageSize: number;
    name?: string;
    enabled?: boolean;
  }) => requestClient.get<Page<Job>>(base, { params }),
  tasks: () => requestClient.get<Record<string, string>>(base + '/tasks'),
  save: (spec: JobSpec, id?: number) =>
    id
      ? requestClient.put<Job>(base + '/' + id, spec)
      : requestClient.post<Job>(base, spec),
  enable: (job: Job) =>
    requestClient.put(base + '/' + job.id + '/enabled', {
      enabled: !job.enabled,
    }),
  run: (id: number) => requestClient.post<JobRun>(base + '/' + id + '/run'),
  remove: (id: number) => requestClient.delete(base + '/' + id),
  runs: (params: { page: number; pageSize: number; jobId?: number }) =>
    requestClient.get<Page<JobRun>>(base + '/runs', { params }),
};
