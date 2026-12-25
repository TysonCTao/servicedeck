import { useEffect, useState } from "react";
import Icon from "./Icon";
import Modal from "./common/Modal";
import EnvironmentCard from "./EnvironmentCard";
import EnvironmentFormModal from "./EnvironmentFormModal";
import { deleteEnvironment, detectEnvironments, getEnvironmentState, openEnvironmentDirectory } from "../api/backend";
import { ENVIRONMENT_TYPES } from "../utils/constants";
import { t } from "../i18n";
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
        if (active) setError(loadError.message || t("environment.error.loadFailed"));
      } finally {
        if (active) setLoading(false);
      }
    }
    void load();
    return () => {
      active = false;
    };
  }, []);

  // Rebuilt on every render so the group names follow the active language.
  const groups = ENVIRONMENT_TYPES
    .map((type) => ({
      ...type,
      items: state.items.filter((item) => item.type === type.key),
    }))
    .filter((group) => group.items.length);

  const autoCount = state.items.filter((item) => item.source === "detected").length;
  const manualCount = state.items.filter((item) => item.source === "manual").length;

  async function handleDetect() {
    setDetecting(true);
    setError("");
    try {
      const next = await detectEnvironments();
      setState(normalizeEnvironmentState(next));
    } catch (detectError) {
      setError(detectError.message || t("environment.error.detectFailed"));
    } finally {
      setDetecting(false);
    }
  }

  async function handleOpenDirectory(item) {
    setError("");
    try {
      await openEnvironmentDirectory(item.id);
    } catch (openError) {
      setError(openError.message || t("environment.error.openFailed"));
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
      setDeleteError(deleteFailure.message || t("vm.env.error.deleteFailed"));
    } finally {
      setDeleteBusy(false);
    }
  }

  return (
    <div className="environment-view">
      <header className="environment-header">
        <div>
          <h1>{t("nav.environments")}</h1>
          <p className="environment-meta">
            {t("environment.meta", { total: state.items.length, auto: autoCount, manual: manualCount })}
            {state.lastScannedAt ? t("environment.metaScanned", { time: state.lastScannedAt }) : ""}
          </p>
        </div>
        <div className="environment-header-actions">
          <button
            type="button"
            className={`toolbar-icon-button${detecting ? " refreshing" : ""}`}
            onClick={handleDetect}
            disabled={loading || detecting}
            aria-label={t("common.refresh")}
            aria-busy={detecting}
            data-tooltip={t("common.refresh")}
          >
            <Icon type="refresh" className="button-icon" />
          </button>
          <button
            type="button"
            className="toolbar-icon-button"
            onClick={openCreateForm}
            disabled={loading}
            aria-label={t("services.action.add")}
            data-tooltip={t("services.action.add")}
          >
            <Icon type="plus" className="button-icon" />
          </button>
        </div>
      </header>

      {error ? <div className="environment-error" role="alert">{error}</div> : null}

      <div className="environment-scroll">
      {loading ? (
        <div className="environment-empty-state">{t("environment.loading")}</div>
      ) : groups.length === 0 ? (
        <div className="environment-empty-state">
          <strong>{detecting ? t("environment.detectingTitle") : t("vm.env.empty.title")}</strong>
          <p>{detecting ? t("environment.detectingBody") : t("environment.emptyBody")}</p>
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
        <Modal title={t("environment.delete.title")} onClose={() => !deleteBusy && setDeleting(null)} showClose={false}>
          <div className="confirm-dialog-body">
            <p>{t("environment.delete.confirmLead")} <strong>{deleting.name}</strong> {t("environment.delete.confirmTail")}</p>
            {deleteError ? <div className="environment-error" role="alert">{deleteError}</div> : null}
          </div>
          <div className="form-actions modal-form-actions">
            <button type="button" className="ghost-button" onClick={() => setDeleting(null)} disabled={deleteBusy}>{t("common.cancel")}</button>
            <button type="button" className="danger-button" onClick={confirmDelete} disabled={deleteBusy}>
              {deleteBusy ? t("vm.deleting") : t("app.confirmDelete")}
            </button>
          </div>
        </Modal>
      ) : null}
    </div>
  );
}
