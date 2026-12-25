import { fromJsonString, toJsonString } from '@bufbuild/protobuf';
import { ReviewCardSchema, type ReviewCard, type Rating } from '$api/review/v1/review_pb.js';

const storage = 'orin:offline:v1';
export type Pack = { owner:string; cards:ReviewCard[]; pending:Rating[]; synced:number; skipped:number };
export type Vault = { key:CryptoKey; salt:string; revision:string|null };

export function snapshot() { return localStorage.getItem(storage); }
export function discard(revision:string|null) {
  if (snapshot() !== revision) throw Error('Changed in another tab');
  localStorage.removeItem(storage);
}

async function derive(password:string, salt:string) {
  const raw = await crypto.subtle.importKey('raw', new TextEncoder().encode(password), 'PBKDF2',false,['deriveKey']);
  return crypto.subtle.deriveKey({name:'PBKDF2',salt:new TextEncoder().encode(salt),hash:'SHA-256',iterations:600000},
    raw,{name:'AES-GCM',length:256},false,['encrypt','decrypt']);
}

export async function unlock(password:string, revision:string|null):Promise<{vault:Vault; pack?:Pack}> {
  const {salt,iv,data} = revision ? JSON.parse(revision) : {salt:crypto.randomUUID()};
  const key = await derive(password,salt);
  const vault = {key,salt,revision};
  if (!revision) return {vault};
  const bytes = await crypto.subtle.decrypt({name:'AES-GCM',iv:new Uint8Array(iv)},key,Uint8Array.from(atob(data),c=>c.charCodeAt(0)));
  const pack = JSON.parse(new TextDecoder().decode(bytes));
  pack.cards = pack.cards.map((s:string) => fromJsonString(ReviewCardSchema,s));
  return {vault,pack};
}

export async function store(vault:Vault, pack:Pack) {
  const iv = crypto.getRandomValues(new Uint8Array(12));
  const text = JSON.stringify({...pack,cards:pack.cards.map(c => toJsonString(ReviewCardSchema,c))});
  const encrypted = new Uint8Array(await crypto.subtle.encrypt({name:'AES-GCM',iv},vault.key,new TextEncoder().encode(text)));
  let binary = '';
  for (let i=0;i<encrypted.length;i+=8192) binary += String.fromCharCode(...encrypted.subarray(i,i+8192));
  const revision = JSON.stringify({salt:vault.salt,iv:[...iv],data:btoa(binary)});
  if (snapshot() !== vault.revision) throw Error('Changed in another tab');
  localStorage.setItem(storage,revision);
  vault.revision = revision;
}
