import { createConnectTransport } from '@connectrpc/connect-web';
import { createClient } from '@connectrpc/connect';
import { AgentService } from '$api/agent/v1/agent_pb.js';
import { UserService } from '$api/user/v1/user_pb.js';
import { DeckService } from '$api/deck/v1/deck_pb.js';
import { NoteService } from '$api/note/v1/note_pb.js';
import { ReviewService } from '$api/review/v1/review_pb.js';
import { TransferService } from '$api/transfer/v1/transfer_pb.js';

export function clients(fetch?: typeof globalThis.fetch) {
  const transport = createConnectTransport({
    baseUrl: import.meta.env.VITE_API_URL ?? (import.meta.env.DEV ? 'http://localhost:8080' : ''),
    fetch,
  });
  return {
    agentClient: createClient(AgentService, transport),
    userClient: createClient(UserService, transport),
    deckClient: createClient(DeckService, transport),
    noteClient: createClient(NoteService, transport),
    reviewClient: createClient(ReviewService, transport),
    transferClient: createClient(TransferService, transport),
  };
}

export const { agentClient, userClient, deckClient, noteClient, reviewClient, transferClient } = clients();
