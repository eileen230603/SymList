import { useEffect, useState } from "react";
import type { Projection, StudyCatalog } from "../types/symList";
import "./ProjectionsField.css";

export type ProjectionsFieldProps = {
  projections: Projection[];
  studies?: StudyCatalog[];
  activeStudyId?: number | null;
  selectedIds: number[];
  modality: string;
  quickCode: string;
  quickName: string;
  busy: boolean;
  addingQuick: boolean;
  onToggleProjection: (id: number, checked: boolean) => void;
  onQuickCodeChange: (value: string) => void;
  onQuickNameChange: (value: string) => void;
  onAddQuickProjection: () => void;
};

export function ProjectionsField({
  projections,
  studies = [],
  activeStudyId = null,
  selectedIds,
  modality,
  quickCode,
  quickName,
  busy,
  addingQuick,
  onToggleProjection,
  onQuickCodeChange,
  onQuickNameChange,
  onAddQuickProjection,
}: ProjectionsFieldProps) {
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [selectedStudyId, setSelectedStudyId] = useState<number | "TODAS">("TODAS");

  const activeStudies = studies.filter((st) => st.id != null && st.active);

  useEffect(() => {
    if (!isModalOpen) return;
    if (activeStudyId != null && activeStudies.some((st) => st.id === activeStudyId)) {
      setSelectedStudyId(activeStudyId);
    } else {
      setSelectedStudyId("TODAS");
    }
  }, [isModalOpen, activeStudyId, studies]);

  const visibleProjections = projections
    .filter((pr) => pr.active || selectedIds.includes(pr.id))
    .filter((pr) => {
      if (!modality) return true;
      return (
        !pr.modality || pr.modality === modality || selectedIds.includes(pr.id)
      );
    });

  const modalProjections =
    selectedStudyId === "TODAS"
      ? visibleProjections
      : visibleProjections.filter(
          (pr) => pr.studyId === selectedStudyId || pr.studyId == null
        );

  const selectedItems = visibleProjections.filter((pr) =>
    selectedIds.includes(pr.id)
  );

  return (
    <div className="field-item full-width">
      <div
        className={`field-header-row ${
          selectedIds.length === 0 ? "is-empty" : "has-selection"
        }`}
      >
        <div className="field-header-copy">
          <span className="field-label">Proyecciones (selección múltiple)</span>
          <small className="field-hint">
            Abre el menú para elegir proyecciones (ej. frontal y lateral) o
            agregar una rápida.
          </small>
        </div>
        <button
          type="button"
          className="secondary menu-trigger-btn"
          disabled={busy}
          onClick={() => setIsModalOpen(true)}
        >
          Menú de proyecciones ({selectedItems.length})
        </button>
      </div>

      {selectedIds.length > 0 && (
        <div className="projections-box">
          {visibleProjections.length > 0 ? (
            <div className="projections-checklist">
              {visibleProjections.map((pr) => {
                const checked = selectedIds.includes(pr.id);
                return (
                  <label
                    key={pr.id}
                    className={checked ? "projection-chip active" : "projection-chip"}
                  >
                    <input
                      type="checkbox"
                      checked={checked}
                      onChange={(e) => onToggleProjection(pr.id, e.target.checked)}
                    />
                    <span className="projection-code">{pr.code}</span>
                    <span className="projection-name">{pr.name}</span>
                    {pr.modality && (
                      <span className="projection-mod">{pr.modality}</span>
                    )}
                  </label>
                );
              })}
            </div>
          ) : (
            <p className="projections-empty">
              No hay proyecciones disponibles. Agrega una abajo.
            </p>
          )}

          <div className="quick-projection-bar">
            <input
              type="text"
              className="quick-code-input"
              placeholder="Código (ej. FRN)"
              maxLength={12}
              value={quickCode}
              onChange={(e) => onQuickCodeChange(e.target.value.toUpperCase())}
            />
            <input
              type="text"
              className="quick-name-input"
              placeholder="Nombre (ej. FRONTAL)"
              value={quickName}
              onChange={(e) => onQuickNameChange(e.target.value)}
            />
            <button
              type="button"
              className="secondary quick-add-btn"
              disabled={busy || addingQuick}
              onClick={onAddQuickProjection}
            >
              + Agregar proyección
            </button>
          </div>
        </div>
      )}
      <small className="field-hint">
        Marca una o varias proyecciones (ej. frontal y lateral), ábrelas desde el
        menú o agrega una rápida.
      </small>

      {isModalOpen && (
        <div
          className="fujifilm-modal-backdrop"
          role="dialog"
          aria-modal="true"
          onClick={() => setIsModalOpen(false)}
        >
          <div className="fujifilm-modal" onClick={(e) => e.stopPropagation()}>
            <div className="fujifilm-modal-tabs">
              <button
                type="button"
                className={selectedStudyId === "TODAS" ? "active" : ""}
                onClick={() => setSelectedStudyId("TODAS")}
              >
                TODAS
              </button>
              {activeStudies.map((st) => (
                <button
                  key={st.id}
                  type="button"
                  className={selectedStudyId === st.id ? "active" : ""}
                  onClick={() => setSelectedStudyId(st.id!)}
                >
                  {st.name}
                </button>
              ))}
            </div>

            <div className="fujifilm-modal-body">
              <div className="fujifilm-modal-grid">
                {modalProjections.map((pr) => {
                  const checked = selectedIds.includes(pr.id);
                  return (
                    <button
                      key={pr.id}
                      type="button"
                      className={checked ? "fujifilm-tile selected" : "fujifilm-tile"}
                      onClick={() => onToggleProjection(pr.id, !checked)}
                    >
                      <strong>{pr.code}</strong>
                      <span>{pr.name}</span>
                    </button>
                  );
                })}
              </div>

              <div className="fujifilm-modal-selected">
                <div className="fujifilm-selected-header">
                  Seleccionadas ({selectedItems.length})
                </div>
                {selectedItems.length === 0 ? (
                  <p>Haz clic en una proyección para agregarla.</p>
                ) : (
                  <ul>
                    {selectedItems.map((item) => (
                      <li key={item.id}>
                        <span>
                          {item.code} — {item.name}
                        </span>
                        <button
                          type="button"
                          onClick={() => onToggleProjection(item.id, false)}
                        >
                          ×
                        </button>
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            </div>

            <div className="fujifilm-modal-footer">
              <button
                type="button"
                className="secondary"
                onClick={() => setIsModalOpen(false)}
              >
                Cerrar
              </button>
              <button
                type="button"
                className="primary"
                onClick={() => setIsModalOpen(false)}
              >
                OK
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}