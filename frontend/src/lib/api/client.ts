import { createConnectTransport } from '@connectrpc/connect-web';
import { createClient } from '@connectrpc/connect';
import { UserService } from '$api/user/v1/user_pb.js';
import { DeckService } from '$api/deck/v1/deck_pb.js';
import { NoteService } from '$api/note/v1/note_pb.js';
import { ReviewService } from '$api/review/v1/review_pb.js';
import { TransferService } from '$api/transfer/v1/transfer_pb.js';

const transport = createConnectTransport({
  baseUrl: import.meta.env.VITE_API_URL ?? (import.meta.env.DEV ? 'http://localhost:8080' : ''),
});

export const userClient     = createClient(UserService, transport);
export const deckClient     = createClient(DeckService, transport);
export const noteClient     = createClient(NoteService, transport);
export const reviewClient   = createClient(ReviewService, transport);
export const transferClient = createClient(TransferService, transport);
