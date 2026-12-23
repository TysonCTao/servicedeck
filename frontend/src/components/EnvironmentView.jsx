import { useEffect, useMemo, useState } from "react";
import Icon from "./Icon";
import Modal from "./common/Modal";
import EnvironmentCard from "./EnvironmentCard";
import EnvironmentFormModal from "./EnvironmentFormModal";
import { deleteEnvironment, detectEnvironments, getEnvironmentState, openEnvironmentDirectory } from "../api/backend";
import { ENVIRONMENT_TYPES } from "../utils/constants";
import "./EnvironmentView.css";

function normalizeEnvironmentState(value) {
  return {
    items: Array.isArray(value?.items) ? value.items : [],
    lastScannedAt: value?.lastScannedAt || "",
  };
}

export default function EnvironmentView() {
  const [state, setState] = useState({ items: [], lastScannedAt: "" });
  const [loading, setLoading] = useState(true);
  const [detecting, setDetecting] = useState(false);
  const [error, setError] = useState("");
  const [showForm, setShowForm] = useState(false);
  const [editing, setEditing] = useState(null);
  const [deleting, setDeleting] = useState(null);
  const [deleteBusy, setDeleteBusy] = useState(false);
  const [deleteError, setDeleteError] = useState("");

  useEffect(() => {
    let active = true;
    async function load() {
      setLoading(true);
      try {
        const stored = await getEnvironmentState();
        if (!active) return;
        const normalized = normalizeEnvironmentState(stored);
        setState(normalized);
        if (!normalized.lastScannedAt) {
          setDetecting(true);
          try {
            const detected = await detectEnvironments();
            if (active) setState(normalizeEnvironmentState(detected));
          } finally {
            if (active) setDetecting(false);
          }
        }
      } catch (loadError) {
        if (active) setError(loadError.message || "加载环境信息失败");
      } finally {
        if (active) setLoading(false);
      }
    }
    void load();
    return () => {
      active = false;
    };
  }, []);

  const groups = useMemo(
    () => ENVIRONMENT_TYPES
      .map((type) => ({
        ...type,
        items: state.items.filter((item) => item.type === type.key),
      }))
      .filter((group) => group.items.length),
    [state.items],
  );

  const autoCount = state.items.filter((item) => item.source === "detected").length;
  const manualCount = state.items.filter((item) => item.source === "manual").length;

  async function handleDetect() {
    setDetecting(true);
    setError("");
    try {
      const next = await detectEnvironments();
      setState(normalizeEnvironmentState(next));
    } catch (detectError) {
      setError(detectError.message || "环境检测失败");
    } finally {
      setDetecting(false);
    }
  }

  async function handleOpenDirectory(item) {
    setError("");
    try {
      await openEnvironmentDirectory(item.id);
    } catch (openError) {
      setError(openError.message || "打开目录失败");
    }
  }

  function openCreateForm() {
    setEditing(null);
    setShowForm(true);
  }

  function openEditForm(item) {
    setEditing(item);
    setShowForm(true);
  }

  function handleFormClose() {
    setShowForm(false);
    setEditing(null);
  }

  function handleFormSaved(next) {
    setState(normalizeEnvironmentState(next));
    setShowForm(false);
    setEditing(null);
    setError("");
  }

  async function confirmDelete() {
    if (!deleting) return;
    setDeleteBusy(true);
    setDeleteError("");
    try {
      const next = await deleteEnvironment(deleting.id);
      setState(normalizeEnvironmentState(next));
      setDeleting(null);
    } catch (deleteFailure) {
      setDeleteError(deleteFailure.message || "删除环境失败");
    } finally {
      setDeleteBusy(false);
    }
  }

  return (
    <div className="environment-view">
      <header className="environment-header">
        <div>
          <h1>环境</h1>
          <p className="environment-meta">
            共 {state.items.length} 个环境 · 自动检测 {autoCount} · 手动添加 {manualCount}
            {state.lastScannedAt ? ` · 上次检测 ${state.lastScannedAt}` : ""}
          </p>
        </div>
        <div className="environment-header-actions">
          <button
            type="button"
            className={`toolbar-icon-button${detecting ? " refreshing" : ""}`}
            onClick={handleDetect}
            disabled={loading || detecting}
            aria-label={detecting ? "正在检测环境" : "重新检测环境"}
            aria-busy={detecting}
            data-tooltip={detecting ? "正在检测环境" : "重新检测环境"}
          >
            <Icon type="refresh" className="button-icon" />
          </button>
          <button
            type="button"
            className="toolbar-icon-button"
            onClick={openCreateForm}
            disabled={loading}
            aria-label="手动添加环境"
            data-tooltip="手动添加环境"
          >
            <Icon type="plus" className="button-icon" />
          </button>
        </div>
      </header>

      {error ? <div className="environment-error" role="alert">{error}</div> : null}

      <div className="environment-scroll">
      {loading ? (
        <div className="environment-empty-state">正在读取环境信息...</div>
      ) : groups.length === 0 ? (
        <div className="environment-empty-state">
          <strong>{detecting ? "正在检测本机环境..." : "还没有环境信息"}</strong>
          <p>{detecting ? "正在读取 Git、Node.js、Python、Java 的注册信息与可执行文件。" : "可以点击右上角的检测按钮扫描已注册环境，或点击添加按钮登记一个环境。"}</p>
        </div>
      ) : (
        <div className="environment-groups">
          {groups.map((group) => (
            <section className="environment-section" key={group.key}>
              <div className="environment-group-head">
                <span className="environment-group-icon"><Icon type={group.icon} className="environment-group-icon-img" /></span>
                <h2>{group.label}</h2>
                <span className="environment-group-count">{group.items.length}</span>
              </div>
              <div className="environment-grid">
                {group.items.map((item) => (
                  <EnvironmentCard
                    key={item.id}
                    item={item}
                    onOpen={handleOpenDirectory}
                    onEdit={openEditForm}
                    onDelete={(environment) => {
                      setDeleteError("");
                      setDeleting(environment);
                    }}
                  />
                ))}
              </div>
            </section>
          ))}
        </div>
      )}
      </div>

      {showForm ? (
        <EnvironmentFormModal
          key={editing?.id || "new-environment"}
          entry={editing}
          onClose={handleFormClose}
          onSaved={handleFormSaved}
        />
      ) : null}

      {deleting ? (
        <Modal title="删除环境" onClose={() => !deleteBusy && setDeleting(null)} showClose={false}>
          <div className="confirm-dialog-body">
            <p>确定要删除手动环境 <strong>{deleting.name}</strong> 吗？删除后无法恢复。</p>
            {deleteError ? <div className="environment-error" role="alert">{deleteError}</div> : null}
          </div>
          <div className="form-actions modal-form-actions">
            <button type="button" className="ghost-button" onClick={() => setDeleting(null)} disabled={deleteBusy}>取消</button>
            <button type="button" className="danger-button" onClick={confirmDelete} disabled={deleteBusy}>
              {deleteBusy ? "删除中..." : "确认删除"}
            </button>
          </div>
        </Modal>
      ) : null}
    </div>
  );
}
