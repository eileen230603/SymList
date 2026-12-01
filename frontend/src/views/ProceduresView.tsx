import type { FormEvent } from "react";
import {
  fields,
  modalitySuggestions,
  sexSuggestions,
} from "../constants/dicom";
import type {
  FieldKey,
  Procedure,
  Projection,
  StudyCatalog,
  TagCatalog,
} from "../types/symList";
import {
  dicomMaxLength,
  fromInputTime,
  fromIsoDate,
  toInputTime,
  toIsoDate,
} from "../utils/dicomFormat";
import { ComboInput } from "../components/ComboInput";
import { ProjectionsField } from "../components/ProjectionsField";
import { DICOMSequences, TagHint } from "../components/DICOMFields";

type ProceduresViewProps = {
  form: Procedure;
  tags: TagCatalog;
  editingId: number | null;
  studies: StudyCatalog[];
  projections: Projection[];
  quickProjCode: string;
  quickProjName: string;
  addingQuickProj: boolean;
  busy: boolean;
  onChangeForm: (updater: (prev: Procedure) => Procedure) => void;
  onQuickProjCodeChange: (value: string) => void;
  onQuickProjNameChange: (value: string) => void;
  onAddQuickProjection: () => void;
  onSubmit: (event: FormEvent<HTMLFormElement>) => void;
  onCancel: () => void;
};

export function ProceduresView({
  form,
  tags,
  editingId,
  studies,
  projections,
  quickProjCode,
  quickProjName,
  addingQuickProj,
  busy,
  onChangeForm,
  onQuickProjCodeChange,
  onQuickProjNameChange,
  onAddQuickProjection,
  onSubmit,
  onCancel,
}: ProceduresViewProps) {
  const setFieldValue = (key: FieldKey, value: string) => {
    const nextValue =
      key === "sex" || key === "modality" ? value.toUpperCase() : value;
    onChangeForm((prev) => ({ ...prev, [key]: nextValue }));
  };

  return (
    <section className="card panel" aria-labelledby="procedure-title">
      <h2 id="procedure-title">
        {editingId === null
          ? "Datos del procedimiento"
          : "Editar procedimiento"}
      </h2>
      <p className="muted">
        Completa la información del paciente y del estudio programado.
      </p>
      <form onSubmit={onSubmit}>
        <div className="field-grid">
          {fields.map((field) => {
            const required = field.required ?? tags[field.key]?.presence === "1";
            const maxLength = dicomMaxLength(tags, field.key);
            return (
            <div key={field.key} className="field-item">
              <label>
                {field.label}
                {field.kind === "date" && (
                  <div className="combo-box">
                    <input
                      type="text"
                      className="combo-text"
                      required={required}
                      placeholder={field.placeholder}
                      maxLength={maxLength}
                      value={form[field.key] ?? ""}
                      onChange={(e) => setFieldValue(field.key, e.target.value)}
                    />
                    <input
                      type="date"
                      className="combo-picker"
                      aria-label={`Selector ${field.label}`}
                      value={toIsoDate(form[field.key] ?? "")}
                      onChange={(e) =>
                        setFieldValue(field.key, fromIsoDate(e.target.value))
                      }
                    />
                  </div>
                )}
                {field.kind === "time" && (
                  <div className="combo-box">
                    <input
                      type="text"
                      className="combo-text"
                      required={required}
                      placeholder={field.placeholder}
                      maxLength={maxLength}
                      value={form[field.key] ?? ""}
                      onChange={(e) => setFieldValue(field.key, e.target.value)}
                    />
                    <input
                      type="time"
                      step="1"
                      className="combo-picker"
                      aria-label={`Selector ${field.label}`}
                      value={toInputTime(form[field.key] ?? "")}
                      onChange={(e) =>
                        setFieldValue(field.key, fromInputTime(e.target.value))
                      }
                    />
                  </div>
                )}
                {field.kind === "sex" && (
                  <ComboInput
                    value={form[field.key] ?? ""}
                    options={sexSuggestions.filter(option => tags.sex?.allowedValues?.includes(option.value) ?? true)}
                    placeholder={field.placeholder}
                    maxLength={maxLength}
                    required={required}
                    toggleLabel="Mostrar opciones de sexo"
                    menuLabel="Opciones de sexo"
                    onChange={(val) => setFieldValue(field.key, val)}
                  />
                )}
                {field.kind === "modality" && (
                  <ComboInput
                    value={form[field.key] ?? ""}
                    options={modalitySuggestions}
                    placeholder={field.placeholder}
                    required={required}
                    maxLength={maxLength}
                    toggleLabel="Mostrar opciones de modalidad"
                    menuLabel="Opciones de modalidad"
                    onChange={(val) => setFieldValue(field.key, val)}
                  />
                )}
                {!field.kind && (
                  <input
                    required={required}
                    maxLength={maxLength}
                    placeholder={field.placeholder}
                    value={form[field.key] ?? ""}
                    onChange={(e) => setFieldValue(field.key, e.target.value)}
                  />
                )}
              </label>
              <TagHint tags={tags} field={field.key} />
              {field.hint && <small className="field-hint">{field.hint}</small>}
            </div>
            );
          })}

          <label>Prioridad solicitada
            <select value={form.requestedProcedurePriority ?? ""} onChange={e => setFieldValue("requestedProcedurePriority", e.target.value)}>
              <option value="">Sin prioridad indicada</option>
              {(tags.requestedProcedurePriority?.allowedValues ?? []).map(value => <option key={value}>{value}</option>)}
            </select>
            <TagHint tags={tags} field="requestedProcedurePriority" />
          </label>

          <div className="field-item full-width">
            <label>
              Estudio del catálogo
              <select
                value={form.studyId ?? ""}
                onChange={(e) => {
                  const selectedId = e.target.value
                    ? Number(e.target.value)
                    : null;
                  const chosen = studies.find((s) => s.id === selectedId);
                  onChangeForm((prev) => ({
                    ...prev,
                    studyId: selectedId,
                    studyCode: chosen?.code ?? "",
                    procedureDescription: chosen
                      ? chosen.name
                      : prev.procedureDescription,
                    modality: chosen?.modality
                      ? chosen.modality
                      : prev.modality,
                  }));
                }}
              >
                <option value="">
                  — Seleccionar del catálogo (opcional) —
                </option>
                {studies
                  .filter((s) => s.active || s.id === form.studyId)
                  .map((s) => (
                    <option key={s.id ?? s.code} value={s.id ?? ""}>
                      {s.code} — {s.name}
                      {s.modality ? ` (${s.modality})` : ""}
                    </option>
                  ))}
              </select>
            </label>
            <small className="field-hint">
              Al elegir un estudio se autocompletan el código, la descripción y
              la modalidad (si aplica).
            </small>
          </div>

          <div className="field-item full-width">
            <label>
              Descripción
              <textarea
                placeholder="Describe el estudio solicitado"
                value={form.procedureDescription}
                onChange={(e) =>
                  onChangeForm((prev) => ({
                    ...prev,
                    procedureDescription: e.target.value,
                  }))
                }
              />
            </label>
            <TagHint tags={tags} field="procedureDescription" />
            <small className="field-hint">
              Ejemplo: Tomografía de cráneo sin contraste.
            </small>
          </div>

        <ProjectionsField
            projections={projections}
            studies={studies}
            activeStudyId={form.studyId}
            selectedIds={form.projectionIds ?? []}
            modality={form.modality}
            quickCode={quickProjCode}
            quickName={quickProjName}
            busy={busy}
            addingQuick={addingQuickProj}
            onToggleProjection={(id, checked) => {
              const current = form.projectionIds ?? [];
              const nextIds = checked
                ? [...current, id]
                : current.filter((itemId) => itemId !== id);
              onChangeForm((prev) => ({ ...prev, projectionIds: nextIds }));
            }}
            onQuickCodeChange={onQuickProjCodeChange}
            onQuickNameChange={onQuickProjNameChange}
            onAddQuickProjection={onAddQuickProjection}
          />
        </div>

        <DICOMSequences tags={tags} form={form} setForm={value => onChangeForm(() => value)} />

        <div className="panel-actions">
          {editingId !== null && (
            <button type="button" className="secondary" onClick={onCancel}>
              Cancelar
            </button>
          )}
          <button className="primary" disabled={busy} type="submit">
            Guardar
          </button>
        </div>
      </form>
    </section>
  );
}
