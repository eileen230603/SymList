import { pageSize } from "../constants/dicom";
import type { Procedure } from "../types/symList";
import { displayDate } from "../utils/dicomFormat";

type WorklistViewProps = {
  procedures: Procedure[];
  lastSync: string;
  search: string;
  modality: string;
  station: string;
  date: string;
  page: number;
  busy: boolean;
  onSearchChange: (value: string) => void;
  onModalityChange: (value: string) => void;
  onStationChange: (value: string) => void;
  onDateChange: (value: string) => void;
  onPageChange: (nextPage: number) => void;
  onEdit: (row: Procedure) => void;
  onInspect: (id: number, accession: string) => void;
  onDelete: (row: Procedure) => void;
  renderSearchIcon: () => React.ReactNode;
};

export function WorklistView({
  procedures,
  lastSync,
  search,
  modality,
  station,
  date,
  page,
  busy,
  onSearchChange,
  onModalityChange,
  onStationChange,
  onDateChange,
  onPageChange,
  onEdit,
  onInspect,
  onDelete,
  renderSearchIcon,
}: WorklistViewProps) {
  const modalities = [
    ...new Set(procedures.map((p) => p.modality).filter(Boolean)),
  ].sort();

  const stations = [
    ...new Set(
      procedures.map((p) => p.scheduledStationAETitle).filter(Boolean),
    ),
  ].sort();

  const query = search.trim().toLowerCase();
  const filtered = procedures.filter(
    (p) =>
      (!query ||
        [p.patientName, p.patientId, p.accessionNumber].some((value) =>
          value.toLowerCase().includes(query),
        )) &&
      (!modality || p.modality === modality) &&
      (!station || p.scheduledStationAETitle === station) &&
      (!date || p.scheduledDate === date.replaceAll("-", "")),
  );

  const pageCount = Math.max(1, Math.ceil(filtered.length / pageSize));
  const currentPage = Math.min(page, pageCount - 1);
  const visible = filtered.slice(
    currentPage * pageSize,
    (currentPage + 1) * pageSize,
  );

  return (
    <>
      <section className="card summary" aria-label="Resumen de worklist">
        <div>
          <span>Estudios programados</span>
          <strong>{procedures.length}</strong>
        </div>
        <span>Última sincronización {lastSync || "—"}</span>
      </section>

      <section className="card worklist" aria-label="Estudios programados">
        <div className="filters">
          <label className="search">
            {renderSearchIcon()}
            <input
              aria-label="Buscar paciente, ID o accession"
              placeholder="Buscar paciente, ID o accession"
              value={search}
              onChange={(e) => {
                onSearchChange(e.target.value);
                onPageChange(0);
              }}
            />
          </label>
          <select
            aria-label="Filtrar por modalidad"
            value={modality}
            onChange={(e) => {
              onModalityChange(e.target.value);
              onPageChange(0);
            }}
          >
            <option value="">Modalidad</option>
            {modalities.map((value) => (
              <option key={value}>{value}</option>
            ))}
          </select>
          <select
            aria-label="Filtrar por estación"
            value={station}
            onChange={(e) => {
              onStationChange(e.target.value);
              onPageChange(0);
            }}
          >
            <option value="">Estación</option>
            {stations.map((value) => (
              <option key={value}>{value}</option>
            ))}
          </select>
          <input
            className="date-filter"
            type="date"
            aria-label="Filtrar por fecha"
            value={date}
            onChange={(e) => {
              onDateChange(e.target.value);
              onPageChange(0);
            }}
          />
          {date && (
            <button
              type="button"
              className="text-button"
              onClick={() => {
                onDateChange("");
                onPageChange(0);
              }}
            >
              Quitar fecha
            </button>
          )}
        </div>

        <div className="table-scroll">
          <table>
            <thead>
              <tr>
                <th>Paciente</th>
                <th>Patient ID</th>
                <th>Accession Number</th>
                <th>Modalidad</th>
                <th>Procedimiento</th>
                <th>Estudio</th>
                <th>Proyecciones</th>
                <th>Fecha</th>
                <th>Hora</th>
                <th>Station AE</th>
                <th>Acciones</th>
              </tr>
            </thead>
            <tbody>
              {visible.map((row) => (
                <tr key={row.id ?? row.accessionNumber}>
                  <th scope="row">{row.patientName}</th>
                  <td>{row.patientId}</td>
                  <td>{row.accessionNumber}</td>
                  <td>{row.modality || "—"}</td>
                  <td>{row.procedureDescription || "—"}</td>
                  <td>
                    <strong>{row.studyCode || "—"}</strong>
                  </td>

                  <td>
                    {row.projections && row.projections.length > 0
                      ? row.projections.map((pr) => pr.code).join(", ")
                      : "—"}
                  </td>
                  <td>{displayDate(row.scheduledDate)}</td>
                  <td>
                    {row.scheduledTime.length >= 4
                      ? row.scheduledTime.slice(0, 2) +
                        ":" +
                        row.scheduledTime.slice(2, 4)
                      : row.scheduledTime || "—"}
                  </td>
                  <td>
                    {row.scheduledStationAETitle ? (
                      <span className="pill">
                        {row.scheduledStationAETitle}
                      </span>
                    ) : (
                      "—"
                    )}
                  </td>
                  <td>
                    <div className="row-actions">
                      <button
                        type="button"
                        className="text-button"
                        onClick={() => onEdit(row)}
                      >
                        Editar
                      </button>
                      {row.id !== undefined && <button type="button" className="text-button" onClick={() => onInspect(row.id!, row.accessionNumber)}>Ver datos DICOM</button>}
                      <button
                        type="button"
                        className="text-button danger"
                        disabled={busy}
                        onClick={() => onDelete(row)}
                      >
                        Eliminar
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
              {visible.length === 0 && (
                <tr>
                  <td className="empty" colSpan={11}>
                    Sin procedimientos para mostrar
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>

        <footer className="table-footer">
          <span>
            Mostrando {visible.length} de {filtered.length} estudios
          </span>
          <div className="pagination" aria-label="Paginación">
            <button
              type="button"
              aria-label="Página anterior"
              disabled={currentPage === 0}
              onClick={() => onPageChange(currentPage - 1)}
            >
              ‹
            </button>
            <span>
              {currentPage + 1} / {pageCount}
            </span>
            <button
              type="button"
              aria-label="Página siguiente"
              disabled={currentPage + 1 === pageCount}
              onClick={() => onPageChange(currentPage + 1)}
            >
              ›
            </button>
          </div>
        </footer>
      </section>
    </>
  );
}
