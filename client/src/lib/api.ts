import type { Experiment, ExperimentEvent, ExperimentsResponse, SymbolInfo, WorkerCounts } from "./types";
import { recordServerTime } from "./useServerClock";

// Same-origin by default: nginx (prod) and the Vite dev server both proxy /api to the API.
// Set VITE_API_URL at build time to point at a separately hosted API.
const API_URL = import.meta.env.VITE_API_URL ?? "/api/v1";

function getHeaders() {
  const token = localStorage.getItem("token");
  return {
    "Content-Type": "application/json",
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
  };
}

async function get<T>(path: string, failure: string): Promise<T> {
  const res = await fetch(`${API_URL}${path}`, { headers: getHeaders() });
  if (!res.ok) {
    if (res.status === 401) throw new Error("Unauthorized");
    throw new Error(failure);
  }
  return res.json();
}

/** POST, surfacing the API's `error` message when it sends one. */
async function post<T>(path: string, failure: string, payload?: unknown): Promise<T> {
  const res = await fetch(`${API_URL}${path}`, {
    method: "POST",
    headers: getHeaders(),
    body: JSON.stringify(payload),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw new Error(err.error || failure);
  }
  return res.json();
}

export async function fetchExperiments(): Promise<ExperimentsResponse> {
  const data = await get<ExperimentsResponse>("/experiments", "Failed to fetch experiments");
  recordServerTime(data.server_time);
  return { ...data, experiments: data.experiments ?? [] };
}

export async function fetchExperimentById(id: string): Promise<Experiment> {
  const data = await get<Experiment>(`/experiments/${id}`, "Failed to fetch experiment");
  recordServerTime(data.server_time);
  return data;
}

export const fetchWorkers = () => get<WorkerCounts>("/workers", "Failed to fetch workers");

export async function searchSymbols(query: string): Promise<SymbolInfo[]> {
  if (!query) return [];
  const data = await get<{ symbols: SymbolInfo[] }>(
    `/data/symbols/search?q=${encodeURIComponent(query)}`,
    "Failed to search symbols",
  );
  return data.symbols;
}

export const createExperiment = (payload: Record<string, unknown>) =>
  post<unknown>("/experiments", "Failed to create experiment", payload);

export const cancelExperiment = (id: string) =>
  post<unknown>(`/experiments/${id}/cancel`, "Failed to cancel experiment");

export const login = (payload: Record<string, unknown>) =>
  post<{ token?: string }>("/auth/login", "Login failed", payload);

export const register = (payload: Record<string, unknown>) =>
  post<{ token?: string }>("/auth/register", "Registration failed", payload);

export function subscribeToExperimentEvents(
  experimentId: string,
  onEvent: (eventType: string, data: ExperimentEvent) => void,
  signal?: AbortSignal
) {
  const token = localStorage.getItem("token");
  // EventSource cannot send headers, so the token goes in the query string.
  const url = `${API_URL}/experiments/${experimentId}/events${token ? `?token=${encodeURIComponent(token)}` : ""}`;

  const eventSource = new EventSource(url);

  eventSource.onmessage = (event) => {
    try {
      const parsed = JSON.parse(event.data) as ExperimentEvent;
      onEvent(parsed.event_type, parsed);
    } catch (err) {
      console.error("Failed to parse SSE message", err);
    }
  };

  // Do not close on error: EventSource reconnects on its own. Polling is the source of truth anyway.

  const close = () => eventSource.close();
  if (signal) {
    if (signal.aborted) close();
    else signal.addEventListener("abort", close, { once: true });
  }

  return close;
}
