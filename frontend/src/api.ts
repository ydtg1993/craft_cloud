import { ref } from "vue";
export type Profile = {
  ID: string;
  Name: string;
  Username: string;
  Phone: string;
  API: number;
  Saved: boolean;
};
export type Auth = {
  Session: string;
  State: string;
  Info: string;
  Profile: Profile;
  Accounts: Record<string, Profile>;
};
export type NodeInfo = {
  Linked?: "group" | "supergroup" | "channel";
  Recalled?: boolean;
  ReadOnly?: boolean;
  HistoryBefore?: number;
  HistoryAfter?: number;
  ID: string;
  Name: string;
  Original: string;
  Local?: string;
  Caption: string;
  CaptionMode: string;
  Parent: string;
  FileID: string;
  Chat: string;
  Msg: number;
  Dir: boolean;
  Thumb: boolean;
  Imported: boolean;
  Sync: boolean;
  Size: number;
  Time: number;
};
export type View = {
  Items: NodeInfo[] | null;
  Total: number;
  Dirs: NodeInfo[];
  Trail: NodeInfo[];
  Paths: Record<string, string>;
  Rev: number;
};
export type Prefs = {
  Lang: string;
  Theme: string;
  View: string;
  Concurrency: number;
  Retry: number;
  WindowLimit: number;
  BatchSize: number;
  SingleGB: number;
  DailyFiles: number;
  DailyGB: number;
  Auto: boolean;
  Flat: boolean;
  Limit: boolean;
  Download: string;
};
export type Job = {
  Bundle: string;
  ID: string;
  Item: NodeInfo;
  Kind: string;
  Progress: number;
  Status: string;
  Time: number;
  After: number;
  Error: string;
  LegacySize: string;
  Archived: boolean;
  GroupCount: number;
  Attempts: number;
  Watch: string;
  Auto: boolean;
};
export type Watch = {
  NeedsConfirmation: boolean;
  Batch: string;
  Caption: string;
  ID: string;
  Path: string;
  Name: string;
  Unit: string;
  Every: number;
  Mirror: boolean;
  Remaining: number;
  Last: number;
  LastJob?: number;
  Count: number;
  Total: number;
  Done: number;
  Bytes: number;
  Error: string;
  State: string;
  Running: boolean;
};
export type Summary = {
  Recall: {
    ID: string;
    State: string;
    Name: string;
    Error: string;
    Index: number;
    Total: number;
    Read: number;
    Added: number;
  };
  Pacing: {
    Reason: string;
    Remaining: number;
    Wait: number;
    ServerWait: number;
    DeleteRemaining: number;
    DeleteLimit: number;
    DeleteWait: number;
    Held: boolean;
    Sending: boolean;
  };
  Preview: Record<string, number>;
  Total: number;
  Active: number;
  Today: number;
  Count: number;
  Downloaded: number;
  Rev: number;
  Jobs: Job[];
  JobCount: number;
  JobRev: number;
  JobsUnchanged: boolean;
  JobProgress: Record<string, number>;
  Watches: Watch[];
  Stopped: Record<string, Watch>;
  Settings: Prefs;
};
export const user = ref(""),
  notice = ref(""),
  lang = ref(localStorage.getItem("lang") || "zh"),
  dark = ref(localStorage.getItem("theme") === "dark");
let timer = 0;
export function tell(s: unknown) {
  notice.value = String(s instanceof Error ? s.message : s);
  clearTimeout(timer);
  timer = window.setTimeout(() => (notice.value = ""), 4500);
}
let runtime: Promise<any> | undefined;
export function native() {
  const path = "/wails/runtime.js";
  return (runtime ??= import(/* @vite-ignore */ path));
}
export async function call<T = unknown>(
  op: string,
  p: object = {},
): Promise<T> {
  const Token = user.value;
  const bridge = await native();
  return await bridge.Call.ByName(
    "main.Bridge.Invoke",
    op,
    JSON.stringify({ ...p, Token }),
  );
}
export const media = (id: string, v: string) =>
  "/media?account=" +
  encodeURIComponent(user.value) +
  "&id=" +
  encodeURIComponent(id) +
  "&v=" +
  v;
export function size(n: number) {
  if (!n) return "0 B";
  const i = Math.min(4, Math.floor(Math.log(n) / Math.log(1024)));
  return (
    Number((n / 1024 ** i).toFixed(2)) + " " + ["B", "KB", "MB", "GB", "TB"][i]
  );
}
export function stamp(sec: number) {
  return sec > 0
    ? new Date(sec * 1000).toLocaleString(lang.value, {
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
        hour: "2-digit",
        minute: "2-digit",
        hour12: false,
      })
    : "—";
}
// File searches use the same fixed UTC+8 day boundary as the drive.
export function fileTime(sec: number) {
  const date = new Date((sec + 8 * 3600) * 1000);
  return sec > 0 && date.getUTCFullYear() <= 9999
    ? date.toISOString().slice(0, 19).replace("T", " ")
    : "—";
}
export function iconType(n: NodeInfo) {
  const ext = (n.Original || n.Name).split(".").pop()?.toLowerCase() || "";
  if (n.Dir && n.Linked) return n.Linked === "channel" ? "channel" : "group";
  if (n.Dir) return n.ID === "me" ? "saved" : n.Sync ? "sync" : "folder";
  if (/^(jpe?g|gif|png|webp|bmp)$/.test(ext)) return "image";
  if (/^(mp4|webm|mkv|mov|avi|flv)$/.test(ext)) return "video";
  if (/^(mp3|aac|ogg|wav|m4a|flac)$/.test(ext)) return "audio";
  if (/^(zip|rar|7z|gz)$/.test(ext)) return "archive";
  return "file";
}
