import type { FormEvent } from "react";
import { modalitySuggestions } from "../constants/dicom";
import type { StudyCatalog } from "../types/symList";

type StudiesViewProps = {
  studies: StudyCatalog[];
  studyForm: StudyCatalog;
  editingStudyId: number | null;
  busy: boolean;
  onChangeForm: (next: StudyCatalog) => void;
  onSubmit: (event: FormEvent<HTMLFormElement>) => void;
  onEdit: (item: StudyCatalog) => void;
  onDelete: (item: StudyCatalog) => void;
  onCancelEdit: () => void;
};

export function StudiesView({
  studies,
  studyForm,
  editingStudyId,
  busy,
  onChangeForm,
  onSubmit,
  onEdit,
  onDelete,
  onCancelEdit,
}: StudiesViewProps) {
  return (
    <div className="study-panels">
      <section className="card panel" aria-labelledby="study-form-title">
        <h2 id="study-form-title">
          {editingStudyId === null
            ? "Nuevo estudio en catálogo"
            : "Editar estudio del catálogo"}
        </h2>
        <p className="muted">
          Registra el código de menú/estudio (ej. 0000, 0002, 0107), su nombre y
          modalidad.
        </p>
        <form onSubmit={onSubmit}>
          <div className="field-grid">
            <div className="field-item">
              <label>
                Código del estudio
                <input
                  required
                  placeholder="Ej. 0002 o CRANEO_FRN"
                  value={studyForm.code}
                  onChange={(e) =>
                    onChangeForm({
                      ...studyForm,
                      code: e.target.value.toUpperCase(),
                    })
                  }
                />
              </label>
              <small className="field-hint">
                Código único del menú o estudio en el equipo/catálogo.
              </small>
            </div>

            <div className="field-item">
              <label>
                Nombre del estudio
                <input
                  required
                  placeholder="Ej. CRANE,FRN o CRANEO FRONTAL"
                  value={studyForm.name}
                  onChange={(e) =>
                    onChangeForm({ ...studyForm, name: e.target.value })
                  }
                />
              </label>
              <small className="field-hint">
                Descripción o nombre del estudio radiológico.
              </small>
            </div>

            <div className="field-item">
              <label>
                Modalidad
                <select
                  value={studyForm.modality}
                  onChange={(e) =>
                    onChangeForm({
                      ...studyForm,
                      modality: e.target.value,
                    })
                  }
                >
                  <option value="">Sin especificar</option>
                  {modalitySuggestions.map((mod) => (
                    <option key={mod.value} value={mod.value}>
                      {mod.value} — {mod.label}
                    </option>
                  ))}
                </select>
              </label>
              <small className="field-hint">Ej. CR, DX, MG, CT, MR, US.</small>
            </div>

            <div className="field-item">
              <label className="checkbox-row">
                <input
                  type="checkbox"
                  checked={studyForm.active}
                  onChange={(e) =>
                    onChangeForm({
                      ...studyForm,
                      active: e.target.checked,
                    })
                  }
                />
                Estudio activo
              </label>
              <small className="field-hint">
                Solo los estudios activos deberían ofrecerse al programar.
              </small>
            </div>
          </div>

          <div className="panel-actions">
            {editingStudyId !== null && (
              <button
                type="button"
                className="secondary"
                onClick={onCancelEdit}
              >
                Cancelar edición
              </button>
            )}
            <button className="primary" disabled={busy} type="submit">
              {editingStudyId === null
                ? "Guardar estudio"
                : "Actualizar estudio"}
            </button>
          </div>
        </form>
      </section>

      <section className="card panel" aria-labelledby="study-list-title">
        <h2 id="study-list-title">Catálogo registrado ({studies.length})</h2>
        <div className="table-scroll">
          <table>
            <thead>
              <tr>
                <th>Código</th>
                <th>Nombre</th>
                <th>Modalidad</th>
                <th>Estado</th>
                <th>Acciones</th>
              </tr>
            </thead>
            <tbody>
              {studies.map((item) => (
                <tr key={item.id ?? item.code}>
                  <th scope="row">{item.code}</th>
                  <td>{item.name}</td>
                  <td>{item.modality || "—"}</td>
                  <td>
                    <span className="pill">
                      {item.active ? "Activo" : "Inactivo"}
                    </span>
                  </td>
                  <td>
                    <div className="row-actions">
                      <button
                        type="button"
                        className="text-button"
                        onClick={() => onEdit(item)}
                      >
                        Editar
                      </button>
                      <button
                        type="button"
                        className="text-button danger"
                        disabled={busy}
                        onClick={() => onDelete(item)}
                      >
                        Eliminar
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
              {studies.length === 0 && (
                <tr>
                  <td className="empty" colSpan={5}>
                    Sin estudios registrados en el catálogo
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
}
