// GoのAPI（app/api/internal/httpapi）と同じ形。サーバーとの約束ごと。
export type SubnetInfo = {
  cidr: string;
  network: string;
  broadcast: string;
  firstUsable: string;
  lastUsable: string;
  usableCount: number;
};

export type Fetcher = (url: string) => Promise<Response>;

export async function fetchSubnet(cidr: string, fetcher: Fetcher = fetch): Promise<SubnetInfo> {
  const res = await fetcher(`/api/subnet?cidr=${encodeURIComponent(cidr)}`);
  const body: unknown = await res.json();
  if (!res.ok) {
    const message =
      typeof body === "object" && body !== null && "error" in body
        ? String(body.error)
        : `HTTP ${res.status}`;
    throw new Error(message);
  }
  return body as SubnetInfo;
}
