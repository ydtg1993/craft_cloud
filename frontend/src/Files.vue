<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch } from "vue";
import {
  Home,
  Search,
  CalendarDays,
  ChevronRight,
  ChevronLeft,
  ChevronDown,
  ArrowUpDown,
  LayoutGrid,
  List,
  FolderPlus,
  Upload,
  FolderUp,
  Download,
  PenLine,
  MessageSquareText,
  Trash2,
  Info,
  FolderInput,
  MoreHorizontal,
  RotateCw,
  X,
  FolderOpen,
  LoaderCircle,
  Unlink,
  LogOut,
  FileSearch,
} from "@lucide/vue";
import {
  call,
  tell,
  type Summary,
  type View,
  type NodeInfo,
  type Prefs,
  fileTime,
  size,
  iconType,
  media,
  native,
  user,
} from "./api";
import { t } from "./i18n";
import Modal from "./Modal.vue";
import TimeRange from "./TimeRange.vue";
import SyncProperties from "./SyncProperties.vue";
import SyncEditor from "./SyncEditor.vue";
import FileArt from "./FileArt.vue";
import CloudBadge from "./CloudBadge.vue";
import CraftIcon from "./CraftIcon.vue";
const props = defineProps<{
  summary: Summary;
  visible: boolean;
  offline: boolean;
}>();
const emit = defineEmits<{ refresh: []; save: [Prefs] }>();
const order: Record<string, string> = {
  default: "默认排序",
  az: "名称 A-Z",
  za: "名称 Z-A",
  new: "最新优先",
  old: "最早优先",
  big: "最大优先",
  small: "最小优先",
};
const view = ref<View>({
  Items: [],
  Dirs: [],
  Trail: [],
  Total: 0,
  Rev: 0,
  Paths: {},
});
const selected = ref<NodeInfo[]>([]),
  selection = computed(() => selected.value[0]),
  parent = ref(""),
  search = ref(""),
  sort = ref("default"),
  offset = ref(0);
const start = ref(""),
  end = ref(""),
  filtering = computed(() => Boolean(search.value || start.value || end.value));
function applyRange(from: string, to: string) {
  start.value = from;
  end.value = to;
  close();
}
const impact = ref<{ Files: number; Bytes: number; Scope: string }>();
let previewTurn = 0;
async function previewSelection() {
  const turn = ++previewTurn;
  impact.value = undefined;
  try {
    const result = await call<{ Files: number; Bytes: number; Scope: string }>(
      "impact",
      {
        IDs: selected.value.map((n) => n.ID),
      },
    );
    if (turn === previewTurn) impact.value = result;
  } catch (e) {
    if (turn === previewTurn) error.value = (e as Error).message;
  }
}
const modal = ref(""),
  name = ref(""),
  target = ref(""),
  menu = ref<{ x: number; y: number }>(),
  uploads = ref(false),
  error = ref("");
type Destination = {
  account: string;
  parent: string;
  chat: string;
  path: string;
};
const caption = ref(""),
  followName = ref(false),
  pendingUpload = ref<{ paths: string[]; destination: Destination }>(),
  savingCaption = ref(false);
function description(n: NodeInfo) {
  if (n.CaptionMode === "custom") return n.Caption;
  if (n.CaptionMode === "template")
    return n.Caption.split("{name}").join(n.Name);
  return n.Name;
}
let previewRequest: AbortController | undefined;
let playbackURL = "";
function releasePreview() {
  previewRequest?.abort();
  previewRequest = undefined;
  if (playbackURL) URL.revokeObjectURL(playbackURL);
  playbackURL = "";
}
const preview = ref<{
    Type: string;
    Text?: string;
    Variant?: string;
    Src?: string;
  }>(),
  loading = ref(false),
  dragging = ref(""),
  hover = ref(""),
  area = ref<HTMLElement>();
const list = computed(() => props.summary.Settings.View === "list");
const root = computed(() => view.value.Trail[0]);
const scanning = computed(() => props.summary.Recall.State === "scanning");
const locked = computed(
  () => scanning.value && root.value?.ID === props.summary.Recall.ID,
);
const telegram = computed(() => user.value !== "local" && !props.offline);
const recoverable = computed(
  () =>
    telegram.value &&
    !filtering.value &&
    !!root.value &&
    root.value.ID === parent.value &&
    root.value.ID !== "me" &&
    !root.value.Sync &&
    !root.value.Imported,
);
const fullScan = ref(false);
const writable = computed(
  () =>
    !props.offline &&
    !filtering.value &&
    !root.value?.Sync &&
    !root.value?.ReadOnly &&
    (!locked.value || !!root.value?.HistoryBefore) &&
    !view.value.Trail.some((n) => n.Imported),
);
const syncPath = ref(""),
  propertyID = ref("");
const propertyItem = computed(
  () =>
    view.value.Dirs.find((n) => n.ID === propertyID.value) || selection.value,
);
const syncRoot = computed(() => {
  const n = propertyItem.value;
  if (!n?.Sync || n.Imported) return;
  const r = n.Parent ? trail(n.Parent)[0] : n;
  if (r?.Sync && !r.Imported && !r.Linked) return r;
});
const watched = computed(
  () => new Map(props.summary.Watches.map((w) => [w.ID, w])),
);
const canAddSync = computed(
  () => !parent.value && writable.value && !locked.value,
);
const reusable = computed(() =>
  view.value.Dirs.filter(
    (n) =>
      n.Sync &&
      !n.Parent &&
      !n.Imported &&
      !n.Linked &&
      !watched.value.has(n.ID) &&
      (!n.Local || n.Local === syncPath.value),
  ),
);
function showProperties(id: string) {
  dismiss();
  propertyID.value = id;
  error.value = "";
  modal.value = "属性";
}
async function addSync() {
  dismiss();
  if (!canAddSync.value) return;
  const account = user.value;
  try {
    const path = await call<string>("pick", { Mode: "folder" });
    if (!path || !props.visible || !canAddSync.value || account !== user.value)
      return;
    syncPath.value = path;
    error.value = "";
    modal.value = "添加同步文件夹";
  } catch (e) {
    tell(e);
  }
}
const createdID = ref("");
function syncCreated(id: string) {
  createdID.value = id;
  emit("refresh");
}
// Wait for both views of the new binding. Polling may supersede a list request.
watch([createdID, watched, view], () => {
  const id = createdID.value;
  if (
    !id ||
    !watched.value.has(id) ||
    !view.value.Dirs.some((n) => n.ID === id)
  )
    return;
  createdID.value = "";
  if (modal.value === "添加同步文件夹") showProperties(id);
});
const destination = computed<Destination | undefined>(() => {
  const trail = view.value.Trail;
  if (
    !writable.value ||
    !parent.value ||
    trail.at(-1)?.ID !== parent.value ||
    !root.value?.Chat
  )
    return;
  return {
    account: user.value,
    parent: parent.value,
    chat: root.value.Chat,
    path: trail.map((n) => (n.ID === "me" ? t("收藏夹") : n.Name)).join(" / "),
  };
});
const all = computed(
  () =>
    !!view.value.Items?.length &&
    view.value.Items.length === selected.value.length,
);
const one = computed(() => selected.value.length === 1);
const dirs = computed(() => {
  const r = trail(
    selection.value?.Dir ? selection.value.ID : selection.value?.Parent,
  )[0];
  if (!r) return [];
  return view.value.Dirs.filter(
    (n) =>
      !n.Imported &&
      trail(n.ID)[0]?.ID === r.ID &&
      !trail(n.ID).some((k) => picked(k)),
  ).sort((a, b) => path(a.ID).localeCompare(path(b.ID)));
});
function trail(id: string) {
  const out: NodeInfo[] = [];
  while (id && out.length < view.value.Dirs.length) {
    const n = view.value.Dirs.find((n) => n.ID === id);
    if (!n) break;
    out.unshift(n);
    id = n.Parent;
  }
  return out;
}
function path(id: string) {
  return trail(id)
    .map((n) => n.Name)
    .join(" / ");
}
function protectedItem(n: NodeInfo) {
  const r = n.Parent ? trail(n.Parent)[0] : n;
  return !!(
    n.Imported ||
    n.Recalled ||
    n.Linked ||
    r?.ReadOnly ||
    (scanning.value && r?.ID === props.summary.Recall.ID)
  );
}
const canEdit = computed(
  () =>
    !props.offline &&
    selected.value.length > 0 &&
    selected.value.every(
      (n) => n.ID !== "me" && !protectedItem(n) && (!n.Sync || !n.Parent),
    ),
);
const channel = computed(
  () => !!selection.value?.Dir && !selection.value.Parent,
);
const selectedRoots = computed(
  () =>
    telegram.value &&
    !scanning.value &&
    selected.value.length > 0 &&
    selected.value.every(
      (n) =>
        n.Dir &&
        !n.Parent &&
        n.ID !== "me" &&
        !n.Imported &&
        !!n.Chat &&
        n.Chat !== "me",
    ),
);
const canLeave = computed(
  () =>
    selectedRoots.value &&
    selected.value.every((n) => !n.Linked || n.Linked === "channel"),
);
const destructive = computed(() =>
  ["删除", "退出频道", "从我的文件移除"].includes(modal.value),
);
const submitting = ref(false);
const actions = computed(() => {
  const a: [string, typeof Download][] = props.offline
    ? []
    : [["下载", Download]];
  if (canEdit.value) {
    if (one.value || selected.value.every((x) => !x.Dir))
      a.push(["重命名", PenLine]);
    if (selected.value.every((x) => x.Parent && !x.Sync))
      a.push(["移动到", FolderInput]);
    if (channel.value && one.value && user.value !== "local")
      a.push(["修复频道", RotateCw]);
    if (
      selected.value.every((n) => !!n.Parent) ||
      (user.value === "local" && one.value)
    )
      a.push(["删除", Trash2]);
  }
  if (
    one.value &&
    !props.offline &&
    !selection.value.Dir &&
    !protectedItem(selection.value)
  )
    a.push(["编辑描述", MessageSquareText]);
  if (canLeave.value) a.push(["退出频道", LogOut]);
  if (selectedRoots.value) a.push(["从我的文件移除", Unlink]);
  if (one.value) a.push(["属性", Info]);
  return a;
});
let seq = 0,
  timer = 0,
  unsubscribe: (() => void) | undefined;
async function load() {
  const turn = ++seq;
  try {
    const data = await call<View>("list", {
      Parent: parent.value,
      Text: search.value,
      Start: start.value,
      End: end.value,
      Sort: sort.value,
      Offset: offset.value,
    });
    if (turn !== seq) return;
    if (parent.value && !data.Trail.length) {
      openDir("");
      return;
    }
    view.value = data;
    if (!data.Items?.length && offset.value) {
      offset.value = Math.max(0, offset.value - 100);
      return;
    }
    if (!modal.value)
      selected.value = selected.value.flatMap(
        (n) => data.Items?.filter((a) => a.ID === n.ID) || [],
      );
  } catch (e) {
    tell(e);
  }
}
watch(
  () => props.summary.Rev,
  () => {
    if (view.value.Rev !== props.summary.Rev) load();
  },
);
watch([search, sort, start, end, parent, offset], () => {
  selected.value = [];
  clearTimeout(timer);
  timer = window.setTimeout(load, search.value ? 170 : 0);
  if (area.value) area.value.scrollTop = 0;
});
watch([search, start, end], () => (offset.value = 0));
function openDir(id: string) {
  search.value = "";
  start.value = "";
  end.value = "";
  parent.value = id;
  offset.value = 0;
  selected.value = [];
  dismiss();
  load();
}
function picked(n: NodeInfo) {
  return selected.value.some((x) => x.ID === n.ID);
}
function select(n: NodeInfo, more = false) {
  if (more) {
    selected.value = picked(n)
      ? selected.value.filter((x) => x.ID !== n.ID)
      : [...selected.value, n];
  } else selected.value = [n];
}
function context(e: MouseEvent, n?: NodeInfo) {
  if (n && !picked(n)) select(n);
  if (!n) selected.value = [];
  menu.value = {
    x: Math.min(innerWidth - 208, e.clientX),
    y: Math.max(8, Math.min(innerHeight - 346, e.clientY)),
  };
  uploads.value = false;
}
function dismiss() {
  menu.value = undefined;
  uploads.value = false;
}
function close() {
  previewTurn++;
  impact.value = undefined;
  createdID.value = "";
  if (modal.value === "预览" && loading.value)
    call("cancelPreview", { ID: selection.value?.ID }).catch(() => {});
  releasePreview();
  modal.value = "";
  pendingUpload.value = undefined;
  caption.value = "";
  preview.value = undefined;
  loading.value = false;
  error.value = "";
}
defineExpose({ openDir });
async function libraryAction(op: string) {
  try {
    await call(op, {
      ID: root.value?.ID,
      Mode: fullScan.value ? "all" : "",
    });
    if (op === "recall") {
      close();
      selected.value = [];
      await load();
    }
    emit("refresh");
  } catch (e) {
    if (modal.value) error.value = (e as Error).message || String(e);
    else tell(e);
  }
}
async function act(label: string) {
  dismiss();
  error.value = "";
  if (label === "属性") return showProperties(selection.value.ID);
  if (label === "找回文件") fullScan.value = false;
  if (label === "下载") {
    await download();
    return;
  }
  if (label === "编辑描述") {
    const n = selection.value;
    caption.value = description(n);
    followName.value = !n.CaptionMode || n.CaptionMode === "name";
  }
  if (label === "移动到") target.value = "";
  name.value = label === "重命名" && one.value ? selection.value.Name : "";
  modal.value = label;
  if (destructive.value || label === "修复频道") {
    await previewSelection();
  }
  if (label === "预览") {
    const id = selection.value.ID;
    releasePreview();
    const request = new AbortController();
    previewRequest = request;
    const current = () =>
      !request.signal.aborted &&
      modal.value === label &&
      selection.value?.ID === id;
    loading.value = true;
    try {
      const result = await call<{
        Type: string;
        Text?: string;
        Variant?: string;
      }>("preview", { ID: id });
      if (!current()) return;
      if (result.Type === "audio" || result.Type === "video") {
        // WebKitGTK's media backend cannot resolve Wails' custom URL scheme.
        // Fetch through the webview and let its media player seek in the blob.
        const response = await fetch(media(id, result.Variant!), {
          signal: request.signal,
        });
        if (!response.ok) throw new Error(t("此格式无法播放，请下载后打开。"));
        const source = await response.blob();
        if (!current()) return;
        playbackURL = URL.createObjectURL(source);
      }
      preview.value = { ...result, Src: playbackURL };
    } catch (e) {
      if (current()) error.value = (e as Error).message;
    } finally {
      if (previewRequest === request) loading.value = false;
    }
  }
}
function activate(n: NodeInfo) {
  if (n.Dir) openDir(n.ID);
  else if (filtering.value) openDir(n.Parent);
  else {
    select(n);
    act("预览");
  }
}
async function commit(moveTo = "") {
  const op: Record<string, string> = {
    新建文件夹: "mkdir",
    重命名: "rename",
    删除: "delete",
    退出频道: "leave",
    从我的文件移除: "unlink",
    移动到: "move",
    修复频道: "repair",
  };
  const label = moveTo ? "移动到" : modal.value;
  if (submitting.value) return;
  submitting.value = true;
  try {
    await call(op[label], {
      Scope: destructive.value ? impact.value?.Scope : undefined,
      Targets: ["退出频道", "从我的文件移除"].includes(label)
        ? Object.fromEntries(selected.value.map((n) => [n.ID, n.Chat]))
        : undefined,
      IDs: selected.value.map((n) => n.ID),
      Parent: moveTo || (label === "移动到" ? target.value : parent.value),
      Name: name.value.trim(),
      Text: name.value,
      Confirm: true,
    });
    close();
    selected.value = [];
    await load();
    emit("refresh");
    if (label === "删除" || label === "退出频道") tell(t("已加入队列"));
  } catch (e) {
    if (modal.value) error.value = (e as Error).message;
    if (modal.value === label && destructive.value) await previewSelection();
    else tell(e);
  } finally {
    submitting.value = false;
  }
}
async function saveCaption() {
  if (savingCaption.value) return;
  savingCaption.value = true;
  try {
    if (modal.value === "带描述上传") {
      if (pendingUpload.value)
        await enqueue(
          pendingUpload.value.paths,
          pendingUpload.value.destination,
          caption.value,
        );
      close();
    } else {
      await call("caption", {
        ID: selection.value.ID,
        Text: caption.value,
        Mode: followName.value ? "name" : "custom",
      });
      emit("refresh");
      tell(t("已加入队列"));
      close();
    }
  } catch (e) {
    error.value = (e as Error).message || String(e);
  } finally {
    savingCaption.value = false;
  }
}
async function upload(folder: boolean, files?: string[], askCaption = false) {
  dismiss();
  const dest = destination.value;
  try {
    if (!dest) {
      tell(t("请先进入普通文件夹或收藏夹"));
      return;
    }
    const paths =
      files ||
      (folder
        ? [await call<string>("pick", { Mode: "folder" })]
        : await call<string[]>("pick", { Mode: "files" }));
    if (!paths?.[0]) return;
    if (askCaption) {
      checkDestination(dest);
      pendingUpload.value = { paths, destination: dest };
      caption.value = "";
      followName.value = false;
      error.value = "";
      modal.value = "带描述上传";
      return;
    }
    await enqueue(paths, dest);
  } catch (e) {
    tell(e);
  }
}
function checkDestination(dest: Destination) {
  const current = destination.value;
  if (
    !current ||
    dest.account !== current.account ||
    dest.parent !== current.parent ||
    dest.chat !== current.chat
  ) {
    throw new Error(t("上传目标已变化，请重新选择文件"));
  }
}
async function enqueue(paths: string[], dest: Destination, custom?: string) {
  checkDestination(dest);
  const r = await call<{ Added: number; Skipped: string[] }>("upload", {
    Parent: dest.parent,
    ExpectedChat: dest.chat,
    Paths: paths,
    Mode: custom === undefined ? "" : "custom",
    Text: custom ?? "",
  });
  if (dest.account !== user.value) return;
  tell(
    t("已加入队列") +
      " · " +
      r.Added +
      " → " +
      dest.path +
      (r.Skipped?.length
        ? " / " +
          t("已跳过") +
          " " +
          r.Skipped.length +
          " · " +
          r.Skipped.slice(0, 3).join(", ")
        : ""),
  );
  emit("refresh");
  load();
}
async function download() {
  try {
    const n = selection.value;
    const mode = one.value && !n.Dir ? "save" : "folder";
    const path = await call<string>("pick", {
      Mode: mode,
      Name: n.Name,
      Path: props.summary.Settings.Download,
    });
    if (!path) return;
    await call("download", {
      IDs: selected.value.map((n) => n.ID),
      Path: path,
      Mode: mode,
    });
    tell(t("已加入队列"));
    emit("refresh");
  } catch (e) {
    tell(e);
  }
}
function keydown(e: KeyboardEvent) {
  if (
    !props.visible ||
    modal.value ||
    (e.target as HTMLElement)?.matches("input,select,textarea")
  )
    return;
  if (e.key === "Escape") {
    dismiss();
    selected.value = [];
  }
  if (e.key === "Enter" && one.value) activate(selection.value);
  if (e.key === "Backspace" && parent.value)
    openDir(view.value.Trail.at(-1)?.Parent || "");
  if (e.key === "F2" && one.value && canEdit.value) act("重命名");
  if ((e.metaKey || e.ctrlKey) && e.key === "a") {
    e.preventDefault();
    selected.value = view.value.Items || [];
  }
}
function drag(e: DragEvent, n: NodeInfo) {
  if (!picked(n)) select(n);
  dragging.value = n.ID;
  e.dataTransfer?.setData("text/plain", n.ID);
}
function drop(n: NodeInfo) {
  hover.value = "";
  if (dragging.value && n.Dir && !picked(n)) commit(n.ID);
  dragging.value = "";
}
onMounted(async () => {
  load();
  window.addEventListener("click", dismiss);
  window.addEventListener("keydown", keydown);
  try {
    const runtime = await native();
    unsubscribe = runtime.Events.On(
      "files-dropped",
      (e: { data: string[] }) => {
        if (props.visible && !modal.value) upload(false, e.data);
      },
    );
  } catch {}
});
onBeforeUnmount(() => {
  releasePreview();
  window.removeEventListener("click", dismiss);
  window.removeEventListener("keydown", keydown);
  unsubscribe?.();
  clearTimeout(timer);
});
</script>
<template>
  <section class="files">
    <div class="toolbar row">
      <div class="search">
        <Search /><input
          v-model="search"
          :placeholder="t('搜索所有文件')"
          type="search"
        />
      </div>
      <button
        class="square"
        :class="{ primary: start || end }"
        :aria-label="t('日期筛选')"
        :title="[t('日期筛选'), start, end].filter(Boolean).join(' · ')"
        @click="act('日期筛选')"
      >
        <CalendarDays />
      </button>
      <span class="push"></span>
      <button
        v-if="recoverable"
        class="recall-button"
        :disabled="scanning"
        :title="t('找回文件')"
        @click="act('找回文件')"
      >
        <FileSearch /><span>{{
          t(
            root.HistoryBefore
              ? "继续找回"
              : root.HistoryAfter
                ? "刷新资源"
                : "找回文件",
          )
        }}</span>
      </button>
      <button v-if="writable && !locked" @click="act('新建文件夹')">
        <FolderPlus />{{ t("新建文件夹") }}
      </button>
      <button
        v-if="canAddSync"
        class="add-sync primary"
        :title="t('添加同步文件夹')"
        @click="addSync"
      >
        <CraftIcon name="sync" />{{ t("添加同步文件夹") }}
      </button>
      <button
        v-if="root?.Sync && !root.Imported"
        class="open-sync"
        @click="showProperties(root.ID)"
      >
        <CraftIcon name="sync" />{{ t("同步属性") }}
      </button>
      <div class="split" v-if="destination">
        <button
          class="primary"
          :title="destination.path"
          @click="upload(false)"
        >
          <Upload />{{ t("上传") }}
        </button>
        <button
          class="primary"
          @click.stop="uploads = !uploads"
          :title="t('上传选项')"
          :aria-expanded="uploads"
        >
          <ChevronDown />
        </button>
        <div class="menu" v-if="uploads">
          <small class="upload-path cut" :title="destination.path"
            >→ {{ destination.path }}</small
          >
          <button @click="upload(false, undefined, true)">
            <MessageSquareText />{{ t("带描述上传") }}
          </button>
          <button @click="upload(false)"><Upload />{{ t("上传文件") }}</button
          ><button @click="upload(true)">
            <FolderUp />{{ t("上传文件夹") }}
          </button>
        </div>
      </div>
    </div>
    <div class="between crumb-row">
      <div class="row crumbs">
        <button class="plain" @click="openDir('')">
          <Home />{{ t("全部文件") }}
        </button>
        <template v-if="!filtering" v-for="n in view.Trail" :key="n.ID"
          ><ChevronRight /><button class="plain cut" @click="openDir(n.ID)">
            {{ n.Name }}
          </button></template
        >
        <template v-if="filtering"
          ><ChevronRight /><button class="plain" @click="openDir(parent)">
            {{ t("搜索结果") }} <X /></button
        ></template>
        <small>{{ view.Total }}</small>
      </div>
      <div class="row">
        <label class="btn sort"
          ><ArrowUpDown />{{ t(order[sort])
          }}<select v-model="sort" aria-label="Sort">
            <option v-for="(v, k) in order" :value="k">{{ t(v) }}</option>
          </select></label
        >
        <div class="toggle">
          <button
            v-for="mode in ['grid', 'list']"
            :aria-pressed="summary.Settings.View === mode"
            :key="mode"
            :title="mode"
            :class="{ active: summary.Settings.View === mode }"
            @click="emit('save', { ...summary.Settings, View: mode })"
          >
            <LayoutGrid v-if="mode === 'grid'" /><List v-else />
          </button>
        </div>
      </div>
    </div>
    <div v-if="telegram && summary.Recall.State" class="banner recall-strip">
      <LoaderCircle v-if="scanning" class="spin" /><FileSearch v-else />
      <div class="recall-info">
        <b class="cut"
          >{{ t("找回文件") }} · {{ t(summary.Recall.State) }}
          <template v-if="summary.Recall.Total > 1"
            >{{ summary.Recall.Index }} / {{ summary.Recall.Total }}</template
          >
          · {{ summary.Recall.Name }}</b
        >
        <div>
          {{ t("已检查消息") }} {{ summary.Recall.Read }} · {{ t("新增文件") }}
          {{ summary.Recall.Added }}
        </div>
        <p v-if="summary.Recall.Error">{{ summary.Recall.Error }}</p>
      </div>
      <button
        v-if="scanning"
        class="plain"
        @click="libraryAction('stopRecall')"
      >
        {{ t("暂停") }}
      </button>
      <button
        v-else
        class="plain"
        :title="t('关闭')"
        @click="libraryAction('dismissRecall')"
      >
        <X />
      </button>
    </div>
    <div v-if="root?.ReadOnly && !filtering" class="banner library-readonly">
      {{ t("此会话只读，可以下载已有文件。") }}
    </div>
    <div class="selection between" v-if="selected.length">
      <div class="row">
        <input
          type="checkbox"
          :checked="all"
          @change="selected = all ? [] : view.Items || []"
        />{{ t("已选") }} {{ selected.length }}
      </div>
      <div class="row">
        <button
          v-for="[label, Icon] in actions"
          class="plain"
          @click="act(label)"
          :title="t(label)"
        >
          <component :is="Icon" /><span>{{ t(label) }}</span></button
        ><button class="plain" @click="selected = []"><X /></button>
      </div>
    </div>
    <div
      v-else-if="!parent && !filtering && !summary.Recall.State"
      class="banner starter"
    >
      <CloudBadge />
      <div>
        <b>{{ user === "local" ? t("本地文件空间") : t("频道与文件夹") }}</b>
        <p>{{ t("请先进入普通文件夹或收藏夹") }}</p>
      </div>
      <svg class="flight" viewBox="0 0 196 66" aria-hidden="true">
        <path
          d="M5 48c44-9 76 12 97-8 24-24-24-36-18-10 4 17 38 28 69 0"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-dasharray="4 7"
        />
        <CraftIcon x="143" y="4" width="44" height="44" name="plane" />
      </svg>
      <button class="plain" @click="openDir('me')">
        {{ t("打开收藏夹") }}<ChevronRight />
      </button>
    </div>
    <div
      ref="area"
      class="file-area"
      @click.self="selected = []"
      @contextmenu.prevent.self="context($event)"
    >
      <div
        v-if="view.Items?.length"
        :class="list ? 'file-list' : 'file-grid'"
        @click.self="selected = []"
        @contextmenu.prevent.self="context($event)"
      >
        <div class="table-head" v-if="list">
          <span></span><span>{{ t("名称") }}</span
          ><span>{{ t("大小") }}</span
          ><span>{{ t("时间") }}</span>
        </div>
        <div
          class="entry"
          v-for="n of view.Items"
          :key="n.ID"
          tabindex="0"
          :class="{ selected: picked(n), over: hover === n.ID }"
          :draggable="!!n.Parent && !n.Sync && !protectedItem(n)"
          @dragstart="drag($event, n)"
          @dragend="
            dragging = '';
            hover = '';
          "
          @dragover.prevent="hover = n.Dir ? n.ID : ''"
          @dragleave="hover = ''"
          @drop.stop.prevent="drop(n)"
          @click="
            select(n, $event.ctrlKey || $event.metaKey || $event.shiftKey)
          "
          @dblclick="activate(n)"
          @contextmenu.prevent.stop="context($event, n)"
          @keydown.space.prevent="select(n, true)"
        >
          <input
            :aria-label="n.Name"
            class="check"
            type="checkbox"
            :checked="picked(n)"
            @click.stop
            @change="select(n, true)"
          />
          <div
            class="file-art"
            @click.stop="n.Dir ? openDir(n.ID) : activate(n)"
          >
            <FileArt
              :kind="iconType(n)"
              :name="n.Original || n.Name"
              :compact="list"
            />
            <img
              v-if="n.Thumb"
              :key="n.FileID"
              loading="lazy"
              :src="media(n.ID, 'thumb')"
              @error="($event.target as HTMLImageElement).hidden = true"
              @load="($event.target as HTMLImageElement).hidden = false"
            />
          </div>
          <div class="filename" :title="n.Name">
            <b class="cut">{{ n.Name }}</b><small
              class="cut"
              v-if="filtering"
              >{{ view.Paths[n.ID] || "/" }}</small
            >
          </div>
          <span v-if="list" class="meta">{{ n.Dir ? "—" : size(n.Size) }}</span>
          <small v-if="n.Linked" class="meta"
            >{{
              t(
                n.Linked === "channel"
                  ? "频道"
                  : n.Linked === "supergroup"
                    ? "超级群组"
                    : "群组",
              )
            }}
            · {{ t(n.ReadOnly ? "只读" : "可上传") }}</small
          >
          <small
            v-else-if="n.Sync && n.Dir && !n.Parent && !n.Imported"
            class="meta cut"
          >
            {{ t("同步文件夹") }} ·
            {{ t(watched.get(n.ID)?.State || "stopped") }}
          </small>
          <span v-else-if="list" class="meta">{{ fileTime(n.Time) }}</span>
          <small v-else>{{
            n.ID === "me"
              ? t("收藏夹")
              : n.Sync && n.Dir
                ? t("同步文件夹")
                : n.Dir
                  ? t("文件夹")
                  : size(n.Size)
          }}</small>
          <button
            class="plain more"
            :aria-label="t('操作')"
            @click.stop="context($event, n)"
          >
            <MoreHorizontal />
          </button>
        </div>
      </div>
      <div v-else class="empty">
        <FileArt kind="folder" />
        <h3>
          {{
            filtering ? t("未找到文件") : locked ? t("扫描中") : t("文件夹为空")
          }}
        </h3>
        <button v-if="filtering" @click="openDir('')">
          {{ t("全部文件") }}
        </button>
        <button
          v-else-if="writable && parent"
          class="primary"
          @click="upload(false)"
        >
          <Upload />{{ t("上传文件") }}
        </button>
      </div>
    </div>
    <div class="pager" v-if="view.Total > 100">
      <button :disabled="!offset" @click="offset -= 100"><ChevronLeft /></button
      >{{ offset / 100 + 1 }} / {{ Math.ceil(view.Total / 100)
      }}<button :disabled="offset + 100 >= view.Total" @click="offset += 100">
        <ChevronRight />
      </button>
    </div>
    <div
      class="menu fixed"
      v-if="menu"
      :style="{ left: menu.x + 'px', top: menu.y + 'px' }"
    >
      <template v-if="selected.length"
        ><button
          @click="
            activate(selection);
            dismiss();
          "
          v-if="one"
        >
          <FolderOpen />{{ t("打开") }}</button
        ><button v-for="[label, Icon] of actions" @click="act(label)">
          <component :is="Icon" />{{ t(label) }}
        </button></template
      >
      <template v-else
        ><button @click="load()"><RotateCw />{{ t("刷新") }}</button
        ><button v-if="writable && !locked" @click="act('新建文件夹')">
          <FolderPlus />{{ t("新建文件夹") }}
        </button>
        <button v-if="canAddSync" @click="addSync">
          <CraftIcon name="sync" />{{ t("添加同步文件夹") }}
        </button>
        <button
          v-if="root?.Sync && !root.Imported"
          @click="showProperties(root.ID)"
        >
          <CraftIcon name="sync" />{{ t("同步属性") }}
        </button>
        <template v-if="writable && parent"
          ><button @click="upload(false)"><Upload />{{ t("上传文件") }}</button
          ><button @click="upload(true)">
            <FolderUp />{{ t("上传文件夹") }}
          </button></template
        ></template
      >
    </div>
    <Modal
      v-if="modal"
      :title="modal === '预览' ? selection.Name : t(modal)"
      :wide="modal === '预览'"
      :class="{
        'sync-modal': modal === '属性' && syncRoot,
        'range-modal': modal === '日期筛选',
      }"
      @close="close"
    >
      <template v-if="modal === '找回文件'">
        <b>{{ root?.Name }}</b>
        <p>{{ t("将历史附件加入当前目录，保留已有文件和目录结构。") }}</p>
        <label v-if="root?.HistoryBefore || root?.HistoryAfter"
          ><input type="checkbox" v-model="fullScan" />
          {{ t("重新检查全部历史消息") }}</label
        >
        <div class="end">
          <button @click="close">{{ t("取消") }}</button><button
            class="primary"
            @click="libraryAction('recall')"
          >
            {{ t("确认") }}
          </button>
        </div>
      </template>
      <TimeRange
        v-else-if="modal === '日期筛选'"
        :start="start"
        :end="end"
        @apply="applyRange"
      />
      <form
        v-else-if="modal === '编辑描述' || modal === '带描述上传'"
        @submit.prevent="saveCaption"
      >
        <strong v-if="modal === '编辑描述'" class="cut">{{
          selection.Name
        }}</strong>
        <template v-else-if="pendingUpload">
          <strong class="cut" :title="pendingUpload.destination.path"
            >→ {{ pendingUpload.destination.path }}</strong
          >
          <small
            >{{ pendingUpload.paths.length }} {{ t("个文件") }} ·
            {{ t("所选文件共用以下描述") }}</small
          >
        </template>
        <label class="field"
          >{{ t("文件描述") }}
          <textarea
            rows="5"
            v-model="caption"
            @input="followName = false"
            maxlength="1024"
            :placeholder="t('留空可移除描述')"
            autofocus
          ></textarea>
        </label>
        <div class="between">
          <label v-if="modal === '编辑描述'"
            ><input
              type="checkbox"
              v-model="followName"
              @change="followName && (caption = selection.Name)"
            />
            {{ t("跟随文件名") }}</label
          >
          <span v-else></span><small>{{ caption.length }} / 1024</small>
        </div>
        <div class="end">
          <button type="button" @click="close">{{ t("取消") }}</button>
          <button class="primary" :disabled="savingCaption">
            {{ t(modal === "编辑描述" ? "保存" : "上传") }}
          </button>
        </div>
      </form>
      <SyncEditor
        v-else-if="modal === '添加同步文件夹'"
        :path="syncPath"
        :summary="summary"
        :reuse="reusable"
        @saved="syncCreated"
        @cancel="close"
      />
      <template v-else-if="modal === '属性' && propertyItem">
        <SyncProperties
          v-if="syncRoot && propertyItem.ID === syncRoot.ID"
          :key="syncRoot.ID"
          :folder="syncRoot"
          :summary="summary"
          :offline="offline"
          @refresh="emit('refresh')"
          @save="emit('save', $event)"
        />
        <button
          class="open-sync"
          v-else-if="syncRoot"
          @click="showProperties(syncRoot.ID)"
        >
          <CraftIcon name="sync" />{{ t("同步属性") }} ·
          <span class="cut">{{ syncRoot.Name }}</span>
        </button>
        <component
          :is="syncRoot && !propertyItem.Parent ? 'details' : 'div'"
          class="basic-properties"
          :key="propertyItem.ID"
        >
          <summary v-if="syncRoot && !propertyItem.Parent">
            {{ t("基本信息") }}
          </summary>
          <div class="props">
            <template
              v-for="[label, val] of [
                [t('名称'), propertyItem.Name],
                [t('原始名称'), propertyItem.Original],
                ...(propertyItem.Dir || propertyItem.Imported
                  ? []
                  : [[t('文件描述'), description(propertyItem)]]),
                ...(syncRoot && !propertyItem.Parent
                  ? []
                  : [[t('大小'), size(propertyItem.Size)]]),
                [t('类型'), t(iconType(propertyItem))],
                [t('时间'), fileTime(propertyItem.Time)],
                ['File ID', propertyItem.FileID],
                ['Message ID', propertyItem.Msg],
                ['Chat ID', propertyItem.Chat],
                ['Local ID', propertyItem.ID],
              ]"
              ><b>{{ label }}</b
              ><span>{{ val || "—" }}</span></template
            >
          </div>
        </component>
      </template>
      <template v-else-if="modal === '预览'">
        <div class="row" v-if="loading">
          <LoaderCircle class="spin" />{{
            summary.Preview[selection.ID] || 0
          }}
          %<button @click="close">{{ t("取消") }}</button>
        </div>
        <template v-if="preview">
          <img
            class="preview"
            v-if="preview.Type === 'image'"
            :src="media(selection.ID, preview.Variant!)"
          />
          <video
            class="preview"
            v-if="preview.Type === 'video'"
            :src="preview.Src"
            controls
            @error="error = t('此格式无法播放，请下载后打开。')"
          />
          <audio
            v-if="preview.Type === 'audio'"
            :src="preview.Src"
            controls
            @error="error = t('此格式无法播放，请下载后打开。')"
          />
          <pre v-if="preview.Type === 'text'">{{ preview.Text }}</pre>
          <small v-if="preview.Variant === 'clip'">{{ t("缓存预览") }}</small>
        </template>
        <p
          v-if="!selection.Imported && description(selection)"
          class="caption-text"
        >
          {{ description(selection) }}
        </p>
        <button v-if="!offline" @click="download">
          <Download />{{ t("下载") }}
        </button>
      </template>
      <form v-else @submit.prevent="commit()">
        <template v-if="destructive || modal === '修复频道'">
          <div class="warning">
            {{
              modal === "修复频道"
                ? t("将新建频道并保留旧消息引用。")
                : modal === "退出频道"
                  ? t(
                      "将依次退出所选频道，保留频道和消息。重新加入私有频道可能需要邀请。",
                    )
                  : modal === "从我的文件移除"
                    ? t(
                        "仅移除本地目录、索引和预览缓存。保留 Telegram 会话和消息。",
                      )
                    : telegram
                      ? t(
                          "将分批删除所选文件及子目录内的 Telegram 消息。此操作不可撤销，本地源文件不受影响。",
                        )
                      : t("将移除所选项目及其内容，本地源文件不受影响。")
            }}
          </div>
          <p v-if="modal === '退出频道'">
            {{ t("创建者无法直接退出，可选择“从我的文件移除”。") }}
          </p>
          <p v-if="impact">
            {{ impact.Files }} {{ t("个文件") }} · {{ size(impact.Bytes) }}
          </p>
          <b class="removal-names">{{
            selected.map((n) => n.Name).join("、")
          }}</b>
          <label class="field" v-if="channel && modal === '删除'"
            >{{ t("输入名称以确认") }}<input required v-model="name" autofocus
          /></label>
        </template>
        <select v-else-if="modal === '移动到'" v-model="target" required>
          <option value="" disabled>{{ t("选择目标目录") }}</option>
          <option v-for="n in dirs" :value="n.ID">{{ path(n.ID) }}</option>
        </select>
        <template v-else>
          <input :placeholder="t('名称')" autofocus required v-model="name" />
          <small v-if="modal === '重命名' && !one"
            ><div v-for="(n, i) in selected">
              {{ n.Name }} → {{ name }}-{{ String(i + 1).padStart(3, "0")
              }}{{ n.Name.match(/\.[^.]*$/)?.[0] }}
            </div></small
          >
        </template>
        <div class="end">
          <button type="button" @click="close">{{ t("取消") }}</button><button
            :disabled="
              submitting || ((destructive || modal === '修复频道') && !impact)
            "
            :class="destructive ? 'danger' : 'primary'"
          >
            {{ t(destructive ? modal : "确认") }}
          </button>
        </div>
      </form>
      <p class="error" v-if="error">{{ error }}</p>
    </Modal>
  </section>
</template>
