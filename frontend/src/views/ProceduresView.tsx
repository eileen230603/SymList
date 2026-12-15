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
import { DICOMSequences } from "../components/DICOMFields";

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

  const renderFields = (...keys: FieldKey[]) =>
    fields.filter((field) => keys.includes(field.key)).map((field) => {
      const required = field.required ?? tags[field.key]?.presence === "1";
      const maxLength = dicomMaxLength(tags, field.key);
      return (
        <div key={field.key} className="field-item" data-field={field.key}>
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
                options={sexSuggestions.filter(
                  (option) =>
                    tags.sex?.allowedValues?.includes(option.value) ?? true
                )}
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
        </div>
      );
    });

  return (
    <section className="procedure-panel" aria-labelledby="procedure-title">
      <h2 id="procedure-title">
        {editingId === null
          ? "Datos del procedimiento"
          : "Editar procedimiento"}
      </h2>
      <p className="muted">
        Completa la información del paciente y del estudio programado.
      </p>
      <form onSubmit={onSubmit} className="procedure-form">
        <div className="procedure-cards">
          <section
            className="card procedure-card"
            aria-labelledby="procedure-patient"
          >
            <h3 id="procedure-patient">Información del paciente</h3>
            <div className="field-grid procedure-grid">
              {renderFields("patientName", "patientId", "birthDate", "sex")}
            </div>
          </section>

          <section
            className="card procedure-card"
            aria-labelledby="procedure-study"
          >
            <h3 id="procedure-study">Información del estudio</h3>
            <div className="field-grid procedure-grid">
              <div className="field-item procedure-catalog">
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
              </div>
              {renderFields(
                "accessionNumber",
                "modality",
                "referringPhysicianName"
              )}
              <label className="procedure-priority">
                Prioridad solicitada
                <select
                  value={form.requestedProcedurePriority ?? ""}
                  onChange={(e) =>
                    setFieldValue("requestedProcedurePriority", e.target.value)
                  }
                >
                  <option value="">Sin prioridad indicada</option>
                  {(tags.requestedProcedurePriority?.allowedValues ?? []).map(
                    (value) => (
                      <option key={value}>{value}</option>
                    )
                  )}
                </select>
              </label>
              <div className="field-item procedure-description">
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
              </div>
            </div>
          </section>

          <section
            className="card procedure-card procedure-schedule"
            aria-labelledby="procedure-schedule"
          >
            <h3 id="procedure-schedule">Programación</h3>
            <div className="field-grid procedure-grid">
              {renderFields(
                "scheduledDate",
                "scheduledTime",
                "scheduledStationAETitle"
              )}
            </div>
          </section>

          <section
            className="card procedure-card procedure-projections"
            aria-labelledby="procedure-projections"
          >
            <h3 id="procedure-projections">Proyecciones</h3>
            <div className="field-grid">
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
          </section>

          <section
            className="card procedure-card"
            aria-labelledby="procedure-dicom"
          >
            <h3 id="procedure-dicom">Identificadores DICOM</h3>
            <div className="field-grid procedure-grid">
              {renderFields(
                "studyInstanceUID",
                "requestedProcedureId",
                "scheduledProcedureStepId",
                "scheduledProcedureStepDescription"
              )}
            </div>
            <DICOMSequences
              tags={tags}
              form={form}
              setForm={(value) => onChangeForm(() => value)}
            />
          </section>
        </div>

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