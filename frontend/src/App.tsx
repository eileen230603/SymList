import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import DicomInspector from "./DicomInspector";
import "./App.css";

import type {
  Config,
  Notice,
  Page,
  Procedure,
  Projection,
  StudyCatalog,
  TagCatalog,
} from "./types/symList";

import { DEFAULT_CONFIG, emptyProc, emptyStudy, pages } from "./constants/dicom";

import {
  createProjection,
  deleteProcedure,
  deleteStudy,
  getConfig,
  getDICOMTags,
  getProcedures,
  getProjections,
  getStudies,
  saveProcedure,
  saveStudy,
  syncWorklist,
  updateConfig,
} from "./services/api";
import { StudiesView } from "./views/StudiesView";
import { ConfigView } from "./views/ConfigView";
import { ApiKeysView } from "./views/ApiKeysView";
import { WorklistView } from "./views/WorklistView";
import { ProceduresView } from "./views/ProceduresView";

function Icon({ name }: { name: string }) {
  const paths: Record<string, string> = {
    list: "M5 4h14v16H5z M8 8h8m-8 4h8m-8 4h5",
    file: "M7 3h7l4 4v14H7z M14 3v5h4 M10 12h5m-5 4h5",
    settings:
      "M12 3l8 4.5v9L12 21l-8-4.5v-9z M15 12a3 3 0 1 1-6 0 3 3 0 1 1 6 0",
    sync: "M20 7v5h-5 M4 17v-5h5 M6 8a7 7 0 0 1 12-1l2 5 M4 12l2 5a7 7 0 0 0 12-1",
    search: "M15 15l5 5 M17 10.5a6.5 6.5 0 1 1-13 0 6.5 6.5 0 1 1 13 0",
    plus: "M12 5v14M5 12h14",
    key: "M11 14a5 5 0 1 1 2-4h8v4h-3v3h-3v-3h-4z M8 10h.01",
  };
  return (
    <svg
      aria-hidden="true"
      width="17"
      height="17"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d={paths[name]} />
    </svg>
  );
}

function App() {
  const [view, setView] = useState<Page>("Worklist");
  const [procedures, setProcedures] = useState<Procedure[]>([]);
  const [tags, setTags] = useState<TagCatalog>({});
  const [inspection, setInspection] = useState<{ id: number; accession: string }>();
  const [form, setForm] = useState<Procedure>(emptyProc);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [config, setConfig] = useState<Config>(DEFAULT_CONFIG);
  const [notice, setNotice] = useState<Notice>();
  const [busy, setBusy] = useState(false);
  const [lastSync, setLastSync] = useState("");
  const [search, setSearch] = useState("");
  const [modality, setModality] = useState("");
  const [station, setStation] = useState("");
  const [date, setDate] = useState("");
  const [page, setPage] = useState(0);
  const [studies, setStudies] = useState<StudyCatalog[]>([]);
  const [studyForm, setStudyForm] = useState<StudyCatalog>(emptyStudy);
  const [editingStudyId, setEditingStudyId] = useState<number | null>(null);
  const [projections, setProjections] = useState<Projection[]>([]);
  const [quickProjCode, setQuickProjCode] = useState("");
  const [quickProjName, setQuickProjName] = useState("");
  const [addingQuickProj, setAddingQuickProj] = useState(false);

  const reloadProcedures = async () => setProcedures(await getProcedures());
  const reloadStudies = async () => setStudies(await getStudies());
  const reloadProjections = async () => setProjections(await getProjections());

  useEffect(() => {
    let active = true;
    void getDICOMTags().then(value => { if (active) setTags(value); }).catch(() => {
      if (active) setNotice({ text: "No se pudo cargar el diccionario DICOM.", error: true });
    });
    const showError = (error: Error) => {
      if (!active) return;
      setNotice({
        text: "No se pudo cargar SymList. " + error.message,
        error: true,
      });
    };
    void getProcedures()
      .then((data) => active && setProcedures(data))
      .catch(showError);
    void getConfig()
      .then((data) => active && setConfig(data))
      .catch(showError);
    void getStudies()
      .then((data) => active && setStudies(data))
      .catch(showError);
    void getProjections()
      .then((data) => active && setProjections(data))
      .catch(showError);
    return () => {
      active = false;
    };
  }, []);

  const run = async (action: () => Promise<void>) => {
    setBusy(true);
    setNotice(undefined);
    try {
      await action();
    } catch (error) {
      setNotice({
        text: error instanceof Error ? error.message : "La operación falló.",
        error: true,
      });
    } finally {
      setBusy(false);
    }
  };

  const saveConfig = () =>
    run(async () => {
      setConfig(await updateConfig(config));
      setNotice({ text: "Configuración guardada" });
    });

  const resetStudyForm = () => {
    setStudyForm(emptyStudy);
    setEditingStudyId(null);
  };

  const openStudy = (item?: StudyCatalog) => {
    setStudyForm(item ?? emptyStudy);
    setEditingStudyId(item?.id ?? null);
    setNotice(undefined);
  };

  const submitStudy = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    void run(async () => {
      await saveStudy(studyForm, editingStudyId);
      resetStudyForm();
      await reloadStudies();
      setNotice({
        text:
          editingStudyId === null
            ? "Estudio agregado al catálogo"
            : "Estudio actualizado",
      });
    });
  };

  const removeStudy = (item: StudyCatalog) => {
    if (item.id === undefined) return;
    void run(async () => {
      await deleteStudy(item.id!);
      if (editingStudyId === item.id) resetStudyForm();
      await reloadStudies();
      setNotice({ text: "Estudio eliminado del catálogo" });
    });
  };

  const addQuickProjection = async () => {
    const code = quickProjCode.trim().toUpperCase();
    const name = quickProjName.trim();
    if (!code || !name) {
      setNotice({
        text: "Ingresa código y nombre para la proyección rápida.",
        error: true,
      });
      return;
    }

    setAddingQuickProj(true);
    setNotice(undefined);
    try {
      const created = await createProjection({
        code,
        name,
        modality: form.modality || "",
        active: true,
      });
      await reloadProjections();
      setForm((prev) => ({
        ...prev,
        projectionIds: [
          ...new Set([...(prev.projectionIds ?? []), created.id]),
        ],
      }));
      setQuickProjCode("");
      setQuickProjName("");
      setNotice({
        text: `Proyección ${created.code} agregada y seleccionada`,
      });
    } catch (error) {
      setNotice({
        text:
          error instanceof Error
            ? error.message
            : "No se pudo crear la proyección rápida.",
        error: true,
      });
    } finally {
      setAddingQuickProj(false);
    }
  };

  const sync = () =>
    run(async () => {
      const data = await syncWorklist();
      await reloadProcedures();
      setLastSync(
        new Date().toLocaleTimeString("es", {
          hour: "2-digit",
          minute: "2-digit",
        }),
      );
      setNotice({
        text: "Sincronizados: " + data.synced,
      });
    });

  const resetForm = () => {
    setForm(emptyProc);
    setEditingId(null);
  };

  const openProcedure = (row?: Procedure) => {
    if (!row) {
      setForm(emptyProc);
      setEditingId(null);
    } else {
      setForm({
        ...emptyProc,
        ...row,
        studyId: row.studyId ?? null,
        studyCode: row.studyCode ?? "",
        projectionIds:
          row.projectionIds ?? row.projections?.map((proj) => proj.id) ?? [],
      });
      setEditingId(row.id ?? null);
    }
    setView("Procedimientos");
    setNotice(undefined);
  };

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    void run(async () => {
      await saveProcedure(form, editingId);
      resetForm();
      await reloadProcedures();
      setView("Worklist");
      setNotice({
        text:
          editingId === null
            ? "Procedimiento creado"
            : "Procedimiento actualizado",
      });
    });
  };

  const remove = (row: Procedure) => {
    if (row.id === undefined) return;
    void run(async () => {
      await deleteProcedure(row.id!);
      if (editingId === row.id) resetForm();
      await reloadProcedures();
      setNotice({ text: "Procedimiento eliminado" });
    });
  };

  return (
    <div className="shell">
      <aside className="sidebar">
        <button className="brand" onClick={() => setView("Worklist")}>
          <span>S</span>SymList
        </button>
        <nav aria-label="Gestión">
          <p className="nav-heading">Gestión</p>
          {pages.map((item) => (
            <button
              key={item.name}
              className={item.name === view ? "nav-link active" : "nav-link"}
              aria-current={item.name === view ? "page" : undefined}
              onClick={() => setView(item.name)}
            >
              <Icon name={item.icon} />
              {item.name}
            </button>
          ))}
        </nav>
      </aside>

      <main className="content">
        <header className="page-header">
          <div>
            <h1>{view}</h1>
            <p>{pages.find((item) => item.name === view)?.description}</p>
          </div>
          {view === "Worklist" && (
            <div className="worklist-actions">
              {config.emrUrl.trim() && (
                <button className="secondary" disabled={busy} onClick={sync}>
                  Sincronizar EMR/RIS
                </button>
              )}
              <button className="primary" disabled={busy} onClick={() => void run(reloadProcedures)}>
                <Icon name="sync" />
                Actualizar lista
              </button>
            </div>
          )}
          {view === "Procedimientos" && (
            <button className="primary" onClick={() => openProcedure()}>
              <Icon name="plus" />
              Nuevo
            </button>
          )}
        </header>

        {notice && (
          <div
            className={notice.error ? "notice error" : "notice"}
            role={notice.error ? "alert" : "status"}
          >
            {notice.text}
          </div>
        )}

        {view === "Estudios" && (
          <StudiesView
            studies={studies}
            studyForm={studyForm}
            editingStudyId={editingStudyId}
            busy={busy}
            onChangeForm={setStudyForm}
            onSubmit={submitStudy}
            onEdit={openStudy}
            onDelete={removeStudy}
            onCancelEdit={resetStudyForm}
          />
        )}

        {view === "Worklist" && (
          <WorklistView
            procedures={procedures}
            lastSync={lastSync}
            search={search}
            modality={modality}
            station={station}
            date={date}
            page={page}
            busy={busy}
            onSearchChange={setSearch}
            onModalityChange={setModality}
            onStationChange={setStation}
            onDateChange={setDate}
            onPageChange={setPage}
            onEdit={openProcedure}
            onInspect={(id, accession) => setInspection({ id, accession })}
            onDelete={remove}
            renderSearchIcon={() => <Icon name="search" />}
          />
        )}

        {view === "Procedimientos" && (
          <ProceduresView
            form={form}
            tags={tags}
            editingId={editingId}
            studies={studies}
            projections={projections}
            quickProjCode={quickProjCode}
            quickProjName={quickProjName}
            addingQuickProj={addingQuickProj}
            busy={busy}
            onChangeForm={setForm}
            onQuickProjCodeChange={setQuickProjCode}
            onQuickProjNameChange={setQuickProjName}
            onAddQuickProjection={addQuickProjection}
            onSubmit={submit}
            onCancel={resetForm}
          />
        )}

        {view === "Claves de API" && <ApiKeysView />}

        {view === "Configuración" && (
          <ConfigView
            config={config}
            busy={busy}
            onChange={setConfig}
            onSave={saveConfig}
          />
        )}
      </main>
      {inspection && <DicomInspector id={inspection.id} accession={inspection.accession} onClose={() => setInspection(undefined)} />}
    </div>
  );
}

export default App;
