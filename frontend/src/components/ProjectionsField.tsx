import type { Projection } from "../types/symList";

export type ProjectionsFieldProps = {
  projections: Projection[];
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
  const visibleProjections = projections
    .filter((pr) => pr.active || selectedIds.includes(pr.id))
    .filter((pr) => {
      if (!modality) return true;
      return (
        !pr.modality || pr.modality === modality || selectedIds.includes(pr.id)
      );
    });

  return (
    <div className="field-item full-width">
      <span className="field-label">Proyecciones (selección múltiple)</span>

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

      <small className="field-hint">
        Marca una o varias proyecciones (ej. frontal y lateral) o agrega una
        rápida.
      </small>
    </div>
  );
}