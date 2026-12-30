import type { SubnetInfo } from "./api";

export function SubnetView({ info }: { info: SubnetInfo }) {
  const rows: [string, string][] = [
    ["サブネット", info.cidr],
    ["ネットワークアドレス", info.network],
    ["ブロードキャスト", info.broadcast],
    ["使える範囲", `${info.firstUsable} 〜 ${info.lastUsable}`],
    ["使える台数", `${info.usableCount.toLocaleString("ja-JP")} 台`],
  ];
  return (
    <table aria-label="サブネットの情報">
      <tbody>
        {rows.map(([label, value]) => (
          <tr key={label}>
            <th scope="row">{label}</th>
            <td>{value}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
