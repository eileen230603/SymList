import { useEffect, useRef, useState } from 'react'

type Element = {
  tag: string
  keyword?: string
  vr: string
  vm?: string
  value?: string
  items?: Element[][]
}

type Inspection = {
  elements: Element[]
  errors: { tag?: string; path?: string; message: string }[]
}

function matches(element: Element, query: string) {
  const tag = (value: string) => value.replace(/[(),\s]/g, '').toLowerCase()
  const needle = tag(query)
  return !query || element.keyword?.toLowerCase().includes(query) || (needle !== '' && tag(element.tag).includes(needle))
}

function containsMatch(element: Element, query: string): boolean {
  return !!matches(element, query) || !!element.items?.some(item => item.some(child => containsMatch(child, query)))
}

function Elements({ elements, query }: { elements: Element[]; query: string }) {
  return <ul className="dicom-tree">{elements.map((element, index) => {
    if (!containsMatch(element, query)) return null
    const label = <span className="dicom-entry">
      <code>{element.tag}</code><strong>{element.keyword ?? '—'}</strong>
      <span>{element.vr}{element.vm && <small> · VM {element.vm}</small>}</span>
      <span>{element.vr === 'SQ' ? (element.items?.length ?? 0) + ' ítems' : element.value || '—'}</span>
    </span>
    if (element.vr !== 'SQ') return <li key={index}>{label}</li>
    const childQuery = matches(element, query) ? '' : query
    return <li key={index}>
      <details open={query ? true : undefined}>
        <summary>{label}</summary>
        {element.items?.map((item, itemIndex) => item.length > 0 && item.some(child => containsMatch(child, childQuery)) && (
          <div className="dicom-item" key={itemIndex}>
            <span>Ítem {itemIndex + 1}</span><Elements elements={item} query={childQuery} />
          </div>
        ))}
      </details>
    </li>
  })}</ul>
}

export default function DicomInspector({ id, accession, onClose }: { id: number; accession: string; onClose: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null)
  const [inspection, setInspection] = useState<Inspection>()
  const [error, setError] = useState('')
  const [search, setSearch] = useState('')

  useEffect(() => {
    const element = dialog.current
    element?.showModal()
    return () => element?.close()
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    void fetch('/api/procedures/' + id + '/dicom', { signal: controller.signal })
      .then(async response => {
        if (!response.ok) {
          const data = await response.json().catch(() => ({}))
          throw new Error(data.error || 'No se pudo leer el archivo Worklist.')
        }
        return response.json() as Promise<Inspection>
      })
      .then(setInspection)
      .catch((cause: unknown) => {
        if (!controller.signal.aborted) setError(cause instanceof Error ? cause.message : 'No se pudo leer el archivo Worklist.')
      })
    return () => controller.abort()
  }, [id])

  const query = search.trim().toLowerCase()

  return <dialog className="dicom-inspector" ref={dialog} aria-labelledby="dicom-title" onCancel={event => { event.preventDefault(); onClose() }}>
    <header className="page-header">
      <div><h2 id="dicom-title">Datos DICOM</h2><p>Worklist · {accession}</p></div>
      <button className="secondary" onClick={onClose}>Cerrar</button>
    </header>
    {error && <p className="notice error" role="alert">{error}</p>}
    {!inspection && !error && <p role="status">Leyendo el archivo Worklist…</p>}
    {inspection && <>
      {inspection.errors.length > 0 ? <section className="notice error" aria-labelledby="dicom-errors">
        <h3 id="dicom-errors">Errores de validación ({inspection.errors.length})</h3>
        <ul>{inspection.errors.map((issue, index) => <li key={index}>
          {issue.tag && <code>{issue.tag} </code>}{issue.path && <strong>{issue.path} · </strong>}{issue.message}
        </li>)}</ul>
      </section> : <p className="muted" role="status">Sin errores en los tags soportados.</p>}
      <label className="dicom-search">Buscar por tag o keyword
        <input type="search" placeholder="Ej. (0010,0010) o PatientName" value={search} onChange={e => setSearch(e.target.value)} />
      </label>
      {inspection.elements.some(element => containsMatch(element, query)) ? (
        <Elements elements={inspection.elements} query={query} />
      ) : <p className="empty">{query ? 'Sin coincidencias' : 'Sin elementos legibles'}</p>}
    </>}
  </dialog>
}
