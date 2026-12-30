import { useState, type FormEvent } from "react";
import { fetchSubnet, type Fetcher, type SubnetInfo } from "./api";
import { validateCidr } from "./cidr";
import { SubnetView } from "./SubnetView";

export function App({ fetcher }: { fetcher?: Fetcher }) {
  const [cidr, setCidr] = useState("192.168.10.0/24");
  const [info, setInfo] = useState<SubnetInfo | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    const problem = validateCidr(cidr);
    if (problem) {
      setInfo(null);
      setError(problem);
      return;
    }
    try {
      setInfo(await fetchSubnet(cidr, fetcher));
    } catch (err) {
      setInfo(null);
      setError(err instanceof Error ? err.message : String(err));
    }
  }

  return (
    <main>
      <h1>IPアドレスプランナー</h1>
      <form onSubmit={onSubmit}>
        <label>
          サブネット（CIDR）
          <input value={cidr} onChange={(e) => setCidr(e.target.value)} />
        </label>
        <button type="submit">調べる</button>
      </form>
      {error && <p role="alert">{error}</p>}
      {info && <SubnetView info={info} />}
    </main>
  );
}
