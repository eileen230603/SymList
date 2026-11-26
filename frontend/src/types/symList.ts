export type Projection = {
  id: number;
  studyId?: number | null;
  code: string;
  name: string;
  modality: string;
  active: boolean;
};

export type Procedure = {
  id?: number;
  patientId: string;
  patientName: string;
  birthDate: string;
  sex: string;
  accessionNumber: string;
  modality: string;
  scheduledDate: string;
  scheduledTime: string;
  procedureDescription: string;
  scheduledStationAETitle: string;
  studyId?: number | null;
  studyCode?: string;
  projectionIds?: number[];
  projections?: Projection[];
};

export type StudyCatalog = {
  id?: number;
  code: string;
  name: string;
  modality: string;
  active: boolean;
};

export type Config = {
  emrUrl: string;
  aeTitle: string;
  dicomPort: number;
  useSimulated: boolean;
};

export type Page = "Worklist" | "Procedimientos" | "Estudios" | "Configuración";

export type Notice = {
  text: string;
  error?: boolean;
};

export type FieldKey = Exclude<
  keyof Procedure,
  | "id"
  | "procedureDescription"
  | "studyId"
  | "studyCode"
  | "projectionIds"
  | "projections"
>;

export type ProcedureField = {
  key: FieldKey;
  label: string;
  placeholder?: string;
  hint?: string;
  required?: boolean;
  kind?: "date" | "time" | "sex" | "modality";
};