import { createConnectTransport } from '@connectrpc/connect-web';
import { createClient, Code, ConnectError } from '@connectrpc/connect';
import { AgentService } from '$api/agent/v1/agent_pb.js';
import { UserService } from '$api/user/v1/user_pb.js';
import { DeckService } from '$api/deck/v1/deck_pb.js';
import { NoteService } from '$api/note/v1/note_pb.js';
import { ReviewService } from '$api/review/v1/review_pb.js';
import { TransferService } from '$api/transfer/v1/transfer_pb.js';

let googleAccount = '';

export function bindAccount(id: string) {
  if (googleAccount && googleAccount !== id) location.replace('/decks');
  googleAccount = id;
}

export function clients(fetch?: typeof globalThis.fetch) {
  const transport = createConnectTransport({
    baseUrl: import.meta.env.VITE_API_URL ?? (import.meta.env.DEV ? 'http://localhost:8080' : ''),
    fetch,
    interceptors: [next => async request => {
      if (googleAccount) request.header.set('X-Orin-Account', googleAccount);
      try {
        return await next(request);
      } catch (e) {
        if (googleAccount && e instanceof ConnectError && e.code === Code.Unauthenticated) {
          location.replace('/login?error=expired');
        }
        throw e;
      }
    }],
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
