export type Projection = {
  id: number;
  studyId?: number | null;
  code: string;
  name: string;
  modality: string;
  active: boolean;
};

export type DICOMCode = { codeValue: string; codingSchemeDesignator: string; codingSchemeVersion?: string; codeMeaning: string };
export type StudyReference = { referencedSOPClassUID: string; referencedSOPInstanceUID: string };
export type TagCatalog = Record<string, {
  tag: string; name: string; vr: string; presence?: string; inputRequired?: boolean; allowedValues?: string[];
  rules: { maxLength?: number; unit?: string; format: string };
}>;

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
  referringPhysicianName?: string;
  studyInstanceUID?: string;
  requestedProcedureId?: string;
  requestedProcedurePriority?: string;
  scheduledProcedureStepId?: string;
  scheduledProcedureStepDescription?: string;
  requestedProcedureCode?: DICOMCode | null;
  scheduledProtocolCodes?: DICOMCode[];
  referencedStudies?: StudyReference[];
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

export type Page = "Worklist" | "Procedimientos" | "Estudios" | "Claves de API" | "Configuración";

export type ApiKey = {
  id: number;
  name: string;
  scope: "worklist" | "orders";
  prefix: string;
  createdAt: string;
};

export type CreatedApiKey = ApiKey & { secret: string };

export type Notice = {
  text: string;
  error?: boolean;
};

export type FieldKey = { [K in keyof Procedure]-?: Exclude<Procedure[K], undefined> extends string ? K : never }[keyof Procedure];

export type ProcedureField = {
  key: FieldKey;
  label: string;
  placeholder?: string;
  hint?: string;
  required?: boolean;
  kind?: "date" | "time" | "sex" | "modality";
};
