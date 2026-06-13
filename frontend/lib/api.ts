import { API_BASE_URL } from "@/lib/config";
import type {
  AdminMetrics,
  AuthUser,
  ChatMessage,
  ChatSession,
  ConfigItem,
  LoginResult,
  Role,
  StreamCallbacks,
  Attachment
} from "@/types/api";

type ApiOptions = {
  token?: string | null;
  method?: string;
  body?: unknown;
  signal?: AbortSignal;
};

export class ApiError extends Error {
  status: number;

  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

async function apiFetch<T>(path: string, options: ApiOptions = {}): Promise<T> {
  const headers = new Headers();
  headers.set("Content-Type", "application/json");
  if (options.token) {
    headers.set("Authorization", `Bearer ${options.token}`);
  }

  const response = await fetch(`${API_BASE_URL}${path}`, {
    method: options.method ?? "GET",
    headers,
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
    signal: options.signal
  });

  if (!response.ok) {
    let message = response.statusText || "Request failed";
    try {
      const payload = (await response.json()) as { error?: string };
      message = payload.error ?? message;
    } catch {
      // The API returns JSON errors, but keep a fallback for network edges.
    }
    throw new ApiError(response.status, message);
  }

  if (response.status === 204) {
    return undefined as T;
  }
  return (await response.json()) as T;
}

export function login(email: string, password: string) {
  return apiFetch<LoginResult>("/auth/login", {
    method: "POST",
    body: { email, password }
  });
}

export function getMe(token: string) {
  return apiFetch<AuthUser>("/me", { token });
}

export async function listChats(token: string) {
  const payload = await apiFetch<{ chats: ChatSession[] }>("/chats", { token });
  return payload.chats;
}

export function createChat(token: string, title = "New chat") {
  return apiFetch<ChatSession>("/chats", {
    token,
    method: "POST",
    body: { title }
  });
}

export async function listMessages(token: string, chatId: string) {
  const payload = await apiFetch<{ messages: ChatMessage[] }>(
    `/chats/${chatId}/messages`,
    { token }
  );
  return payload.messages;
}

export function deleteChat(token: string, chatId: string) {
  return apiFetch<void>(`/chats/${chatId}`, {
    token,
    method: "DELETE"
  });
}

export function updateChatTitle(token: string, chatId: string, title: string) {
  return apiFetch<{ title: string }>(`/chats/${chatId}`, {
    token,
    method: "PATCH",
    body: { title }
  });
}

export async function streamChat(
  token: string,
  chatId: string,
  content: string,
  attachments: Attachment[] | undefined,
  callbacks: StreamCallbacks,
  signal?: AbortSignal
): Promise<void> {
  const response = await fetch(`${API_BASE_URL}/chats/${chatId}/stream`, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${token}`,
      "Content-Type": "application/json"
    },
    body: JSON.stringify({ content, attachments }),
    signal
  });

  if (!response.ok || !response.body) {
    let message = response.statusText || "Stream failed";
    try {
      const payload = (await response.json()) as { error?: string };
      message = payload.error ?? message;
    } catch {
      // Stream failures may not have a JSON body.
    }
    throw new ApiError(response.status, message);
  }

  await parseSSE(response.body, callbacks);
}

async function parseSSE(body: ReadableStream<Uint8Array>, callbacks: StreamCallbacks) {
  const reader = body.getReader();
  const decoder = new TextDecoder();
  let buffer = "";

  while (true) {
    const { value, done } = await reader.read();
    if (done) {
      break;
    }
    buffer += decoder.decode(value, { stream: true });

    let boundary = buffer.indexOf("\n\n");
    while (boundary !== -1) {
      const frame = buffer.slice(0, boundary);
      buffer = buffer.slice(boundary + 2);
      handleSSEFrame(frame, callbacks);
      boundary = buffer.indexOf("\n\n");
    }
  }
}

function handleSSEFrame(frame: string, callbacks: StreamCallbacks) {
  const lines = frame.split("\n");
  const event = lines
    .find((line) => line.startsWith("event: "))
    ?.slice("event: ".length)
    .trim();
  const data = lines
    .filter((line) => line.startsWith("data: "))
    .map((line) => line.slice("data: ".length))
    .join("\n");

  if (!event || !data) {
    return;
  }

  const payload = JSON.parse(data) as Record<string, unknown>;
  if (event === "message.delta") {
    callbacks.onDelta(String(payload.delta ?? ""));
  }
  if (event === "message.done") {
    callbacks.onDone(
      payload as Parameters<StreamCallbacks["onDone"]>[0]
    );
  }
  if (event === "title.updated") {
    callbacks.onTitleUpdate?.(String(payload.title ?? ""));
  }
  if (event === "error") {
    callbacks.onError(String(payload.error ?? "Streaming failed"));
  }
}

export async function listConfigs(token: string) {
  const payload = await apiFetch<{ configs: ConfigItem[] }>("/admin/configs", {
    token
  });
  return payload.configs;
}

export async function updateConfigs(
  token: string,
  configs: Array<{ key: string; value: string; isSecret: boolean }>
) {
  const payload = await apiFetch<{ configs: ConfigItem[] }>("/admin/configs", {
    token,
    method: "PUT",
    body: { configs }
  });
  return payload.configs;
}

export function getAdminMetrics(token: string) {
  return apiFetch<AdminMetrics>("/admin/metrics", { token });
}

export async function listUsers(token: string) {
  const payload = await apiFetch<{ users: AuthUser[] }>("/admin/users", {
    token
  });
  return payload.users;
}

export function createUser(
  token: string,
  input: { email: string; password: string; fullName: string; role: Role }
) {
  return apiFetch<AuthUser>("/admin/users", {
    token,
    method: "POST",
    body: input
  });
}
