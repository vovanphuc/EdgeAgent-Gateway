// Gateway API client for server-side and route handler usage

const GATEWAY_URL = process.env.GATEWAY_API_URL || "http://localhost:8080";

export async function gatewayFetch<T>(
  path: string,
  init?: RequestInit
): Promise<T> {
  const res = await fetch(`${GATEWAY_URL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...init?.headers,
    },
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error(`Gateway API error: ${res.status} ${res.statusText}`);
  }
  return res.json();
}

// Client-side fetcher for SWR (uses route handlers as BFF)
export const fetcher = (url: string) =>
  fetch(url).then((r) => {
    if (!r.ok) throw new Error(`Fetch error: ${r.status}`);
    return r.json();
  });
