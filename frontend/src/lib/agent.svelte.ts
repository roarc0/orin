import { agentClient } from './api/client.ts';
import type { Job } from '$api/agent/v1/agent_pb.js';

export const activity = $state({ jobs: [] as Job[], loading: true, failed: false });
export const isActive = (job: Job) => job.status === 'running' || job.status === 'queued';
export const inbox = (deck = 'all') => activity.jobs.filter(j => j.pending > 0 && (deck === 'all' || j.destination === deck));
export const pendingCount = (jobs: Job[]) => jobs.reduce((sum, j) => sum + j.pending, 0);

let version = 0;
let timer: ReturnType<typeof setTimeout>;
export async function refreshJobs() {
  const request = ++version;
  clearTimeout(timer);
  try {
    const { jobs } = await agentClient.listJobs({}, { timeoutMs: 10000 });
    if (request === version) {
      activity.jobs = jobs;
      activity.failed = false;
    }
  } catch {
    if (request === version) activity.failed = true;
  } finally {
    if (request === version) {
      activity.loading = false;
      timer = setTimeout(refreshJobs, activity.jobs.some(isActive) ? 3000 : 60000);
    }
  }
}

export function watchJobs() {
  void refreshJobs();
  window.addEventListener('focus', refreshJobs);
  return () => {
    version++;
    clearTimeout(timer);
    window.removeEventListener('focus', refreshJobs);
  };
}
