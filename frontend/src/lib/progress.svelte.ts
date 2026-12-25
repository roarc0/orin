import { Code, ConnectError } from '@connectrpc/connect';
import { onMount } from 'svelte';
import { userClient } from '#lib/api/client.ts';

// Finish a departing screen's save before reading its slot on the next screen.
const writes = new Map<string, Promise<void>>();

export class Progress {
  warning = $state('');
  status = $state('');
  private slot: string;
  private revision = -1;
  private persisted = '';
  private pending = '';
  private timer?: ReturnType<typeof setTimeout>;
  private writing = false;

  constructor(slot: string) {
    this.slot = slot;
    onMount(() => {
      const flush = () => this.flush();
      document.addEventListener('visibilitychange', flush);
      return () => {
        document.removeEventListener('visibilitychange', flush);
        flush();
      };
    });
  }

  async load() {
    try {
      await writes.get(this.slot);
      const result = await userClient.syncProgress({slot:this.slot}, {timeoutMs:5000});
      this.revision = result.revision;
      this.persisted = this.pending = result.payload;
      return result.revision ? result.payload : undefined;
    } catch {
      this.warning = 'Sync unavailable. Reload to reconnect.';
    }
  }

  save(payload: string, delay = 300) {
    if (this.revision < 0) return;
    this.pending = payload;
    clearTimeout(this.timer);
    if (!this.writing && payload===this.persisted) {
      this.status = payload ? 'Synced' : '';
      return;
    }
    this.status = 'Syncing…';
    if (delay) this.timer = setTimeout(() => this.flush(), delay);
    else this.flush();
  }

  private flush() {
    clearTimeout(this.timer);
    if (this.writing || this.pending === this.persisted || this.revision < 0) return;
    this.writing = true;
    const task = this.write();
    writes.set(this.slot, task);
    void task.then(() => {
      if (writes.get(this.slot) === task) writes.delete(this.slot);
    });
  }

  private async write() {
    try {
      while (this.pending !== this.persisted) {
        const payload = this.pending;
        const result = await userClient.syncProgress({slot:this.slot, payload, revision:this.revision}, {timeoutMs:8000});
        this.persisted = payload;
        this.revision = result.revision;
        this.warning = '';
      }
      this.status = this.persisted ? 'Synced' : '';
    } catch (e) {
      this.status = '';
      if (e instanceof ConnectError && e.code === Code.Aborted) {
        this.revision = -1;
        this.warning = 'Newer progress exists on another device. Sync paused to protect it.';
      } else {
        this.warning = 'Changes haven’t synced. Check your connection.';
      }
    } finally {
      this.writing = false;
    }
  }
}
