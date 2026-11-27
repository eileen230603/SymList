import type { TagCatalog } from "../types/symList";

export function dicomMaxLength(tags: TagCatalog, field: string) {
  const rule = tags[field]?.rules;
  return rule?.unit === "bytes" ? rule.maxLength : undefined;
}

export function displayDate(date: string) {
  return /^\d{8}$/.test(date)
    ? [date.slice(6), date.slice(4, 6), date.slice(0, 4)].join("/")
    : date || "—";
}

export function toIsoDate(yyyymmdd: string) {
  const clean = yyyymmdd.trim();
  return /^\d{8}$/.test(clean)
    ? `${clean.slice(0, 4)}-${clean.slice(4, 6)}-${clean.slice(6, 8)}`
    : "";
}

export function fromIsoDate(isoDate: string) {
  return isoDate.replaceAll("-", "").trim();
}

export function toInputTime(hhmmss: string) {
  const clean = hhmmss.trim();
  return /^\d{6}$/.test(clean)
    ? `${clean.slice(0, 2)}:${clean.slice(2, 4)}:${clean.slice(4, 6)}`
    : "";
}

export function fromInputTime(timeVal: string) {
  if (!timeVal) return "";
  const [hh = "00", mm = "00", ss = "00"] = timeVal.split(":");
  return `${hh.padStart(2, "0")}${mm.padStart(2, "0")}${ss.padStart(2, "0")}`;
}
