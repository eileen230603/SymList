import type {
  Config,
  Procedure,
  ProcedureField,
  StudyCatalog,
} from "../types/symList";

export const pageSize = 8;

export const DEFAULT_CONFIG: Config = {
  emrUrl: "",
  aeTitle: "SYMPHONYMWL",
  dicomPort: 104,
  useSimulated: true,
};

export const emptyProc: Procedure = {
  patientId: "",
  patientName: "",
  birthDate: "",
  sex: "",
  accessionNumber: "",
  modality: "",
  scheduledDate: "",
  scheduledTime: "",
  procedureDescription: "",
  scheduledStationAETitle: "",
  studyId: null,
  studyCode: "",
  projectionIds: [],
  projections: [],
};

export const emptyStudy: StudyCatalog = {
  code: "",
  name: "",
  modality: "",
  active: true,
};

export const pages = [
  {
    name: "Worklist",
    icon: "list",
    description: "Gestiona y sincroniza los estudios programados.",
  },
  {
    name: "Procedimientos",
    icon: "file",
    description: "Registra y edita los procedimientos de la lista de trabajo.",
  },
  {
    name: "Estudios",
    icon: "file",
    description:
      "Registra y administra el catálogo de estudios y códigos de menú.",
  },
  {
    name: "Claves de API",
    icon: "key",
    description: "Genera y revoca claves para las integraciones de Worklist y Órdenes.",
  },
  {
    name: "Configuración",
    icon: "settings",
    description: "Administra el servidor DICOM y la conexión con el EMR/RIS.",
  },
] as const;

export const sexSuggestions = [
  { value: "M", label: "Masculino (M)" },
  { value: "F", label: "Femenino (F)" },
  { value: "O", label: "Otro (O)" },
];

export const modalitySuggestions = [
  { value: "CT", label: "Tomografía computarizada" },
  { value: "MR", label: "Resonancia magnética" },
  { value: "US", label: "Ultrasonido / Ecografía" },
  { value: "DX", label: "Radiografía digital" },
  { value: "MG", label: "Mamografía" },
  { value: "CR", label: "Radiografía computarizada" },
  { value: "XA", label: "Angiografía por rayos X" },
  { value: "OT", label: "Otro" },
];

export const fields: ProcedureField[] = [
  {
    key: "patientName",
    label: "Nombre del paciente",
    placeholder: "Ej. PEREZ^JUAN",
    hint: "Formato DICOM PN: APELLIDO^NOMBRE o nombre completo.",
    required: true,
  },
  {
    key: "patientId",
    label: "ID del paciente",
    placeholder: "Ej. P004",
    hint: "Identificador único del paciente (historia clínica o ID).",
    required: true,
  },
  {
    key: "birthDate",
    label: "Fecha de nacimiento",
    placeholder: "AAAAMMDD",
    hint: "Formato AAAAMMDD (ej. 19920514). Escribe o usa el calendario.",
    kind: "date",
  },
  {
    key: "sex",
    label: "Sexo",
    placeholder: "Ej. F",
    hint: "Sugeridos: M, F, O (admite escritura libre).",
    kind: "sex",
  },
  {
    key: "accessionNumber",
    label: "Accession Number",
    placeholder: "Ej. ACC1004",
    hint: "Identificador único de la orden del estudio.",
    required: true,
  },
  {
    key: "modality",
    label: "Modalidad",
    placeholder: "Ej. DX",
    hint: "Ej. CT, MR, US, DX, MG (puedes elegir o escribir libremente).",
    kind: "modality",
  },
  {
    key: "scheduledDate",
    label: "Fecha programada",
    placeholder: "AAAAMMDD",
    hint: "Formato AAAAMMDD (ej. 20261125). Escribe o usa el calendario.",
    kind: "date",
  },
  {
    key: "scheduledTime",
    label: "Hora programada",
    placeholder: "HHMMSS",
    hint: "Formato 24h HHMMSS (ej. 093000). Escribe o usa el selector.",
    kind: "time",
  },
  {
    key: "scheduledStationAETitle",
    label: "Station AE",
    placeholder: "Ej. FCR-CSL",
    hint: "AE Title de la estación o modalidad asignada.",
  },
  { key: "referringPhysicianName", label: "Médico referente (opcional)", placeholder: "Ej. Pérez^Ana" },
  { key: "studyInstanceUID", label: "UID del estudio", placeholder: "Se genera si queda vacío", required: false },
  { key: "requestedProcedureId", label: "ID del procedimiento solicitado", placeholder: "Usa Accession Number si queda vacío", required: false },
  { key: "scheduledProcedureStepId", label: "ID del paso programado", placeholder: "Usa Accession Number si queda vacío", required: false },
  { key: "scheduledProcedureStepDescription", label: "Descripción del paso programado" },
];
