import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import DicomInspector from './DicomInspector'
import './App.css'

type DICOMCode = { codeValue: string; codingSchemeDesignator: string; codingSchemeVersion?: string; codeMeaning: string }
type StudyReference = { referencedSOPClassUID: string; referencedSOPInstanceUID: string }
type TagCatalog = Record<string, {
  tag: string; name: string; vr: string; presence?: string; inputRequired?: boolean; allowedValues?: string[]
  rules: { maxLength?: number; unit?: string; format: string }
}>

type Procedure = {
  id?: number
  patientId: string
  patientName: string
  birthDate: string
  sex: string
  accessionNumber: string
  modality: string
  scheduledDate: string
  scheduledTime: string
  procedureDescription: string
  referringPhysicianName?: string
  scheduledStationAETitle: string
  studyInstanceUID?: string
  requestedProcedureId?: string
  requestedProcedurePriority?: string
  scheduledProcedureStepId?: string
  scheduledProcedureStepDescription?: string
  requestedProcedureCode?: DICOMCode | null
  scheduledProtocolCodes?: DICOMCode[]
  referencedStudies?: StudyReference[]
}

type Config = {
  emrUrl: string
  aeTitle: string
  dicomPort: number
  useSimulated: boolean
}

type Page = 'Worklist' | 'Procedimientos' | 'Configuración'
type Notice = { text: string; error?: boolean }

const pages = [
  { name: 'Worklist', icon: 'list', description: 'Gestiona y sincroniza los estudios programados.' },
  { name: 'Procedimientos', icon: 'file', description: 'Registra y edita los procedimientos de la lista de trabajo.' },
  { name: 'Configuración', icon: 'settings', description: 'Administra el servidor DICOM y la conexión con el EMR/RIS.' },
] as const

const emptyProc: Procedure = {
  patientId: '', patientName: '', birthDate: '', sex: '', accessionNumber: '',
  modality: '', scheduledDate: '', scheduledTime: '', procedureDescription: '', scheduledStationAETitle: '',
}

type ProcedureTextKey = { [K in keyof Procedure]-?: Exclude<Procedure[K], undefined> extends string ? K : never }[keyof Procedure]
type TextField = { key: ProcedureTextKey; label: string; placeholder?: string; required?: boolean }
const fields: TextField[] = [
  { key: 'patientName', label: 'Apellidos y nombres del paciente', placeholder: 'Apellidos^Nombres' },
  { key: 'patientId', label: 'ID del paciente' },
  { key: 'birthDate', label: 'Fecha de nacimiento', placeholder: 'AAAAMMDD' },
  { key: 'sex', label: 'Sexo', placeholder: 'Ej. F' },
  { key: 'accessionNumber', label: 'Accession Number', required: true },
  { key: 'modality', label: 'Modalidad', placeholder: 'Ej. DX' },
  { key: 'scheduledDate', label: 'Fecha programada', placeholder: 'AAAAMMDD' },
  { key: 'scheduledTime', label: 'Hora programada', placeholder: 'HHMMSS' },
  { key: 'scheduledStationAETitle', label: 'Station AE', placeholder: 'Ej. FCR-CSL' },
  { key: 'referringPhysicianName', label: 'Médico referente (opcional)', placeholder: 'Ej. Pérez^Ana' },
  { key: 'studyInstanceUID', label: 'UID del estudio', placeholder: 'Se genera si queda vacío', required: false },
  { key: 'requestedProcedureId', label: 'ID del procedimiento solicitado', placeholder: 'Usa Accession Number si queda vacío', required: false },
  { key: 'scheduledProcedureStepId', label: 'ID del paso programado', placeholder: 'Usa Accession Number si queda vacío', required: false },
  { key: 'scheduledProcedureStepDescription', label: 'Descripción del paso programado' },
]

const emptyCode: DICOMCode = { codeValue: '', codingSchemeDesignator: '', codeMeaning: '' }
const codeFields = [
  ['codeValue', 'Código'], ['codingSchemeDesignator', 'Esquema de codificación'],
  ['codingSchemeVersion', 'Versión del esquema'], ['codeMeaning', 'Significado'],
] as const

function TagHint({ tags, field }: { tags: TagCatalog; field: string }) {
  const tag = tags[field]
  return tag ? <small className="dicom-hint" title={tag.rules?.format}>{tag.tag} · {tag.name} · {tag.vr}</small> : null
}

function dicomMaxLength(tags: TagCatalog, field: string) {
  const rule = tags[field]?.rules
  return rule?.unit === 'bytes' ? rule.maxLength : undefined
}

function CodeFields({ code, tags, onChange }: { code: DICOMCode; tags: TagCatalog; onChange: (code: DICOMCode) => void }) {
  return <div className="field-grid">{codeFields.map(([field, label]) => (
    <label key={field}>{label}
      <input required={tags[field]?.presence === '1' || tags[field]?.inputRequired} maxLength={dicomMaxLength(tags, field)} value={code[field] ?? ''} onChange={e => onChange({ ...code, [field]: e.target.value })} />
      <TagHint tags={tags} field={field} />
    </label>
  ))}</div>
}

const pageSize = 8

function Icon({ name }: { name: string }) {
  const paths: Record<string, string> = {
    list: 'M5 4h14v16H5z M8 8h8m-8 4h8m-8 4h5',
    file: 'M7 3h7l4 4v14H7z M14 3v5h4 M10 12h5m-5 4h5',
    settings: 'M12 3l8 4.5v9L12 21l-8-4.5v-9z M15 12a3 3 0 1 1-6 0 3 3 0 1 1 6 0',
    sync: 'M20 7v5h-5 M4 17v-5h5 M6 8a7 7 0 0 1 12-1l2 5 M4 12l2 5a7 7 0 0 0 12-1',
    search: 'M15 15l5 5 M17 10.5a6.5 6.5 0 1 1-13 0 6.5 6.5 0 1 1 13 0',
    plus: 'M12 5v14M5 12h14',
  }
  return <svg aria-hidden="true" width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round"><path d={paths[name]} /></svg>
}

function displayDate(date: string) {
  return /^\d{8}$/.test(date) ? [date.slice(6), date.slice(4, 6), date.slice(0, 4)].join('/') : date || '—'
}

async function request<T>(url: string, method = 'GET', body?: unknown): Promise<T> {
  const res = await fetch(url, {
    method,
    ...(body === undefined ? {} : { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }),
  })
  if (!res.ok) {
    const data = await res.json().catch(() => ({}))
    throw new Error(data.tag && data.vr ? data.error + ' · ' + data.tag + ' · ' + data.vr : data.error || 'HTTP ' + res.status)
  }
  return (res.status === 204 ? undefined : await res.json()) as T
}

function App() {
  const [view, setView] = useState<Page>('Worklist')
  const [procedures, setProcedures] = useState<Procedure[]>([])
  const [tags, setTags] = useState<TagCatalog>({})
  const [inspection, setInspection] = useState<{ id: number; accession: string }>()
  const [form, setForm] = useState<Procedure>(emptyProc)
  const [editingId, setEditingId] = useState<number | null>(null)
  const [config, setConfig] = useState<Config>({ emrUrl: '', aeTitle: 'SYMPHONYMWL', dicomPort: 104, useSimulated: true })
  const [notice, setNotice] = useState<Notice>()
  const [busy, setBusy] = useState(false)
  const [lastSync, setLastSync] = useState('')
  const [search, setSearch] = useState('')
  const [modality, setModality] = useState('')
  const [station, setStation] = useState('')
  const [date, setDate] = useState('')
  const [page, setPage] = useState(0)

  useEffect(() => {
    const showError = (error: Error) => setNotice({ text: 'No se pudo cargar SymList. ' + error.message, error: true })
    void request<Procedure[]>('/api/procedures').then(setProcedures).catch(showError)
    void request<Config>('/api/config').then(setConfig).catch(showError)
    void request<TagCatalog>('/api/dicom/tags').then(setTags).catch(showError)
  }, [])

  const reloadProcedures = async () => setProcedures(await request<Procedure[]>('/api/procedures'))

  const run = async (action: () => Promise<void>) => {
    setBusy(true)
    setNotice(undefined)
    try {
      await action()
    } catch (error) {
      setNotice({ text: error instanceof Error ? error.message : 'La operación falló.', error: true })
    } finally {
      setBusy(false)
    }
  }

  const saveConfig = () => run(async () => {
    setConfig(await request<Config>('/api/config', 'PUT', config))
    setNotice({ text: 'Configuración guardada' })
  })

  const sync = () => run(async () => {
    const data = await request<{ synced: number; sourceSimulated: boolean }>('/api/sync', 'POST')
    await reloadProcedures()
    setLastSync(new Date().toLocaleTimeString('es', { hour: '2-digit', minute: '2-digit' }))
    setNotice({ text: 'Sincronizados: ' + data.synced + (data.sourceSimulated ? ' · Datos simulados' : '') })
  })

  const resetForm = () => { setForm(emptyProc); setEditingId(null) }

  const openProcedure = (row?: Procedure) => {
    setForm(row ?? emptyProc)
    setEditingId(row?.id ?? null)
    setView('Procedimientos')
    setNotice(undefined)
  }

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    void run(async () => {
      await request(editingId === null ? '/api/procedures' : '/api/procedures/' + editingId, editingId === null ? 'POST' : 'PUT', form)
      resetForm()
      await reloadProcedures()
      setView('Worklist')
      setNotice({ text: editingId === null ? 'Procedimiento creado' : 'Procedimiento actualizado' })
    })
  }

  const remove = (row: Procedure) => {
    if (row.id === undefined) return
    void run(async () => {
      await request('/api/procedures/' + row.id, 'DELETE')
      if (editingId === row.id) resetForm()
      await reloadProcedures()
      setNotice({ text: 'Procedimiento eliminado' })
    })
  }

  const modalities = [...new Set(procedures.map(p => p.modality).filter(Boolean))].sort()
  const stations = [...new Set(procedures.map(p => p.scheduledStationAETitle).filter(Boolean))].sort()
  const query = search.trim().toLowerCase()
  const filtered = procedures.filter(p =>
    (!query || [p.patientName, p.patientId, p.accessionNumber].some(value => value.toLowerCase().includes(query))) &&
    (!modality || p.modality === modality) &&
    (!station || p.scheduledStationAETitle === station) &&
    (!date || p.scheduledDate === date.replaceAll('-', '')),
  )
  const pageCount = Math.max(1, Math.ceil(filtered.length / pageSize))
  const currentPage = Math.min(page, pageCount - 1)
  const visible = filtered.slice(currentPage * pageSize, (currentPage + 1) * pageSize)

  return (
    <div className="shell">
      <aside className="sidebar">
        <button className="brand" onClick={() => setView('Worklist')}><span>S</span>SymList</button>
        <nav aria-label="Gestión">
          <p className="nav-heading">Gestión</p>
          {pages.map(item => (
            <button key={item.name} className={item.name === view ? 'nav-link active' : 'nav-link'} aria-current={item.name === view ? 'page' : undefined} onClick={() => setView(item.name)}>
              <Icon name={item.icon} />{item.name}
            </button>
          ))}
        </nav>
      </aside>

      <main className="content">
        <header className="page-header">
          <div><h1>{view}</h1><p>{pages.find(item => item.name === view)?.description}</p></div>
          {view === 'Worklist' && <button className="primary" disabled={busy} onClick={sync}><Icon name="sync" />Sincronizar</button>}
          {view === 'Procedimientos' && <button className="primary" onClick={() => openProcedure()}><Icon name="plus" />Nuevo</button>}
        </header>
        {notice && <div className={notice.error ? 'notice error' : 'notice'} role={notice.error ? 'alert' : 'status'}>{notice.text}</div>}

        {view === 'Worklist' && <>
          <section className="card summary" aria-label="Resumen de worklist">
            <div><span>Estudios programados</span><strong>{procedures.length}</strong></div>
            <span>Última sincronización {lastSync || '—'}</span>
          </section>
          <section className="card worklist" aria-label="Estudios programados">
            <div className="filters">
              <label className="search"><Icon name="search" /><input aria-label="Buscar paciente, ID o accession" placeholder="Buscar paciente, ID o accession" value={search} onChange={e => { setSearch(e.target.value); setPage(0) }} /></label>
              <select aria-label="Filtrar por modalidad" value={modality} onChange={e => { setModality(e.target.value); setPage(0) }}>
                <option value="">Modalidad</option>{modalities.map(value => <option key={value}>{value}</option>)}
              </select>
              <select aria-label="Filtrar por estación" value={station} onChange={e => { setStation(e.target.value); setPage(0) }}>
                <option value="">Estación</option>{stations.map(value => <option key={value}>{value}</option>)}
              </select>
              <input className="date-filter" type="date" aria-label="Filtrar por fecha" value={date} onChange={e => { setDate(e.target.value); setPage(0) }} />
              {date && <button className="text-button" onClick={() => { setDate(''); setPage(0) }}>Quitar fecha</button>}
            </div>
            <div className="table-scroll">
              <table>
                <thead><tr><th>Paciente</th><th>Patient ID</th><th>Accession Number</th><th>Modalidad</th><th>Procedimiento</th><th>Fecha</th><th>Hora</th><th>Station AE</th><th>Acciones</th></tr></thead>
                <tbody>
                  {visible.map(row => (
                    <tr key={row.id ?? row.accessionNumber}>
                      <th scope="row">{row.patientName}</th><td>{row.patientId}</td><td>{row.accessionNumber}</td><td>{row.modality || '—'}</td><td>{row.procedureDescription || '—'}</td>
                      <td>{displayDate(row.scheduledDate)}</td><td>{row.scheduledTime.length >= 4 ? row.scheduledTime.slice(0, 2) + ':' + row.scheduledTime.slice(2, 4) : row.scheduledTime || '—'}</td>
                      <td>{row.scheduledStationAETitle ? <span className="pill">{row.scheduledStationAETitle}</span> : '—'}</td>
                      <td><div className="row-actions">
                        <button className="text-button" onClick={() => openProcedure(row)}>Editar</button>
                        {row.id !== undefined && <button className="text-button" onClick={() => setInspection({ id: row.id!, accession: row.accessionNumber })}>Ver datos DICOM</button>}
                        <button className="text-button danger" disabled={busy} onClick={() => remove(row)}>Eliminar</button>
                      </div></td>
                    </tr>
                  ))}
                  {visible.length === 0 && <tr><td className="empty" colSpan={9}>Sin procedimientos para mostrar</td></tr>}
                </tbody>
              </table>
            </div>
            <footer className="table-footer">
              <span>Mostrando {visible.length} de {filtered.length} estudios</span>
              <div className="pagination" aria-label="Paginación">
                <button aria-label="Página anterior" disabled={currentPage === 0} onClick={() => setPage(currentPage - 1)}>‹</button>
                <span>{currentPage + 1} / {pageCount}</span>
                <button aria-label="Página siguiente" disabled={currentPage + 1 === pageCount} onClick={() => setPage(currentPage + 1)}>›</button>
              </div>
            </footer>
          </section>
        </>}

        {view === 'Procedimientos' && (
          <section className="card panel" aria-labelledby="procedure-title">
            <h2 id="procedure-title">{editingId === null ? 'Datos del procedimiento' : 'Editar procedimiento'}</h2>
            <p className="muted">Completa la información del paciente y del estudio programado.</p>
            <form onSubmit={submit}>
              <div className="field-grid">
                {fields.map(field => (
                  <label key={field.key}>{field.label}
                    <input required={field.required ?? (tags[field.key]?.presence === '1')} maxLength={dicomMaxLength(tags, field.key)} placeholder={field.placeholder} value={form[field.key] ?? ''} onChange={e => setForm({ ...form, [field.key]: e.target.value })} />
                    <TagHint tags={tags} field={field.key} />
                  </label>
                ))}
                <label>Prioridad solicitada
                  <select value={form.requestedProcedurePriority ?? ''} onChange={e => setForm({ ...form, requestedProcedurePriority: e.target.value })}>
                    <option value="">Sin prioridad indicada</option>
                    {(tags.requestedProcedurePriority?.allowedValues ?? []).map(value => <option key={value}>{value}</option>)}
                  </select>
                  <TagHint tags={tags} field="requestedProcedurePriority" />
                </label>
                <label className="full-width">Descripción
                  <textarea placeholder="Describe el estudio solicitado" value={form.procedureDescription} onChange={e => setForm({ ...form, procedureDescription: e.target.value })} />
                  <TagHint tags={tags} field="procedureDescription" />
                </label>
              </div>
              <details className="dicom-sequences">
                <summary>Códigos, proyecciones y estudios referenciados</summary>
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
              <div className="panel-actions">
                <button type="button" className="secondary" onClick={() => { resetForm(); setView('Worklist') }}>Cancelar</button>
                <button className="primary" disabled={busy} type="submit">Guardar</button>
              </div>
            </form>
          </section>
        )}

        {view === 'Configuración' && <>
          <section className="card panel station-panel" aria-labelledby="station-title">
            <h2 id="station-title">Estaciones de trabajo</h2>
            <p className="muted">Estaciones asignadas a los procedimientos de la lista.</p>
            <div className="table-scroll">
              <table>
                <thead><tr><th>AE Title de estación</th><th>Modalidades asignadas</th><th>Estudios</th></tr></thead>
                <tbody>{stations.map(value => {
                  const assigned = procedures.filter(p => p.scheduledStationAETitle === value)
                  return <tr key={value}><th scope="row">{value}</th><td>{[...new Set(assigned.map(p => p.modality).filter(Boolean))].join(', ') || '—'}</td><td>{assigned.length}</td></tr>
                })}
                {!stations.length && <tr><td className="empty" colSpan={3}>Sin estaciones asignadas</td></tr>}
                </tbody>
              </table>
            </div>
          </section>
          <form className="settings-grid" onSubmit={e => { e.preventDefault(); void saveConfig() }}>
            <section className="card panel">
              <h2>Servidor DICOM MWL</h2>
              <p className="muted">Datos del servidor de lista de trabajo.</p>
              <div className="field-grid">
                <label>AE Title<input value={config.aeTitle} onChange={e => setConfig({ ...config, aeTitle: e.target.value })} /></label>
                <label>Puerto DICOM<input type="number" value={config.dicomPort || ''} onChange={e => setConfig({ ...config, dicomPort: Number(e.target.value) })} /></label>
              </div>
            </section>
            <section className="card panel">
              <h2>Conexión EMR / RIS</h2>
              <p className="muted">Configura el origen de los procedimientos.</p>
              <div className="field-grid">
                <label className="full-width">URL del servidor<input placeholder="http://servidor/api/appointments" value={config.emrUrl} onChange={e => setConfig({ ...config, emrUrl: e.target.value })} /></label>
                <label className="check full-width"><input type="checkbox" checked={config.useSimulated} onChange={e => setConfig({ ...config, useSimulated: e.target.checked })} />Usar datos simulados</label>
              </div>
              <div className="panel-actions">
                <button className="secondary" type="button" onClick={sync} disabled={busy}>Consultar / Sincronizar</button>
                <button className="primary" type="submit" disabled={busy}>Guardar configuración</button>
              </div>
            </section>
          </form>
        </>}
      </main>
      {inspection && <DicomInspector id={inspection.id} accession={inspection.accession} onClose={() => setInspection(undefined)} />}
    </div>
  )
}

export default App
