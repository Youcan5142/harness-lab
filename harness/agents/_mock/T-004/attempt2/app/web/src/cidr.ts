// CIDR（例: 192.168.0.0/24）の書き間違いを、サーバーに聞く前に見つける。OKなら null、だめなら日本語の理由。
export function validateCidr(text: string): string | null {
  const [address, prefix, ...rest] = text.trim().split("/");
  if (prefix === undefined)
    return "/24 のようにプレフィックス長を付けてください";
  if (rest.length > 0 || !/^\d{1,2}$/.test(prefix) || Number(prefix) > 32)
    return "プレフィックス長は0〜32です";
  const parts = (address ?? "").split(".");
  const okPart = (p: string) =>
    /^(0|[1-9]\d{0,2})$/.test(p) && Number(p) <= 255;
  if (parts.length !== 4 || !parts.every(okPart))
    return "アドレスの数字は0〜255です";
  return null;
}
