import type { DICOMCode, Procedure, TagCatalog } from '../types/symList'
import { dicomMaxLength } from '../utils/dicomFormat'

const emptyCode: DICOMCode = { codeValue: '', codingSchemeDesignator: '', codeMeaning: '' }
const codeFields = [
  ['codeValue', 'Código'], ['codingSchemeDesignator', 'Esquema de codificación'],
  ['codingSchemeVersion', 'Versión del esquema'], ['codeMeaning', 'Significado'],
] as const

export function TagHint({ tags, field }: { tags: TagCatalog; field: string }) {
  const tag = tags[field]
  return tag ? <small className="dicom-hint" title={tag.rules?.format}>{tag.tag} · {tag.name} · {tag.vr}</small> : null
}

function CodeFields({ code, tags, onChange }: { code: DICOMCode; tags: TagCatalog; onChange: (code: DICOMCode) => void }) {
  return <div className="field-grid">{codeFields.map(([field, label]) => (
    <label key={field}>{label}
      <input required={tags[field]?.presence === '1' || tags[field]?.inputRequired} maxLength={dicomMaxLength(tags, field)} value={code[field] ?? ''} onChange={e => onChange({ ...code, [field]: e.target.value })} />
      <TagHint tags={tags} field={field} />
    </label>
  ))}</div>
}

export function DICOMSequences({ tags, form, setForm }: { tags: TagCatalog; form: Procedure; setForm: (form: Procedure) => void }) {
  return <details className="dicom-sequences">
                <summary>Códigos DICOM y estudios referenciados</summary>
                <div className="sequence-group">
                  <h3>Código del procedimiento solicitado</h3>
                  <TagHint tags={tags} field="requestedProcedureCode" />
                  {form.requestedProcedureCode && <CodeFields code={form.requestedProcedureCode} tags={tags} onChange={code => setForm({ ...form, requestedProcedureCode: code })} />}
                  <button type="button" className="text-button" onClick={() => setForm({ ...form, requestedProcedureCode: form.requestedProcedureCode ? null : emptyCode })}>{form.requestedProcedureCode ? 'Quitar código' : 'Añadir código'}</button>
                </div>
                <div className="sequence-group">
                  <h3>Protocolos o proyecciones programadas</h3>
                  <TagHint tags={tags} field="scheduledProtocolCodes" />
                  {(form.scheduledProtocolCodes ?? []).map((code, index, codes) => <div className="sequence-item" key={index}>
                    <CodeFields code={code} tags={tags} onChange={value => setForm({ ...form, scheduledProtocolCodes: codes.map((item, i) => i === index ? value : item) })} />
                    <button type="button" className="text-button" onClick={() => setForm({ ...form, scheduledProtocolCodes: codes.filter((_, i) => i !== index) })}>Quitar protocolo</button>
                  </div>)}
                  <button type="button" className="text-button" onClick={() => setForm({ ...form, scheduledProtocolCodes: [...(form.scheduledProtocolCodes ?? []), emptyCode] })}>Añadir protocolo</button>
                </div>
                <div className="sequence-group">
                  <h3>Estudios referenciados</h3>
                  <TagHint tags={tags} field="referencedStudies" />
                  {(form.referencedStudies ?? []).map((reference, index, references) => <div className="sequence-item" key={index}>
                    <div className="field-grid">
                      {(['referencedSOPClassUID', 'referencedSOPInstanceUID'] as const).map((field, i) => <label key={field}>{i === 0 ? 'UID de clase SOP' : 'UID de instancia SOP'}
                        <input required={tags[field]?.presence === '1'} maxLength={dicomMaxLength(tags, field)} value={reference[field]} onChange={e => setForm({ ...form, referencedStudies: references.map((item, j) => j === index ? { ...item, [field]: e.target.value } : item) })} />
                        <TagHint tags={tags} field={field} />
                      </label>)}
                    </div>
                    <button type="button" className="text-button" onClick={() => setForm({ ...form, referencedStudies: references.filter((_, i) => i !== index) })}>Quitar referencia</button>
                  </div>)}
                  <button type="button" className="text-button" onClick={() => setForm({ ...form, referencedStudies: [...(form.referencedStudies ?? []), { referencedSOPClassUID: '', referencedSOPInstanceUID: '' }] })}>Añadir referencia</button>
                </div>
              </details>
}
