// src/constants/fujifilmCatalog.ts
export const FUJIFILM_TABS = [
  "CABEZA",
  "CUELLO",
  "TORAX ABDOMEN",
  "COLUMNA",
  "CAJA TORACICA",
  "PELVIS",
  "EXTREMIDAD SUPERIOR",
  "EXTREMIDAD INFERIOR",
  "PORTATIL",
  "TOMOGRAFIA",
  "CONTRASTE",
  "PARTES BLANDAS",
  "QC/TEST",
  "RUTINA",
] as const;

export type FujifilmSeedItem = {
  region: (typeof FUJIFILM_TABS)[number];
  code: string;
  name: string;
  modality: string;
  isMenu?: boolean;
  expectedExposures?: number;
};

export const CABEZA_SEED: FujifilmSeedItem[] = [
  // Menús compuestos (botones amarillos en consola)
  { region: "CABEZA", code: "CRANEO_4P", name: "CRANEO 4P", modality: "CR", isMenu: true, expectedExposures: 4 },
  { region: "CABEZA", code: "SCHULLER_STENVERS", name: "SCHULLER/STENVERS", modality: "CR", isMenu: true, expectedExposures: 2 },
  { region: "CABEZA", code: "SENOS_PARANASALES", name: "SENOS PARANASALES", modality: "CR", isMenu: true },
  { region: "CABEZA", code: "HUESOS_NASALES_2P", name: "HUESOS NASALES 2P", modality: "CR", isMenu: true, expectedExposures: 2 },
  { region: "CABEZA", code: "ARCO_ZIGOMATICO_2P", name: "ARCO ZIGOAMTICO 2P", modality: "CR", isMenu: true, expectedExposures: 2 },

  // Proyecciones individuales de CABEZA
  { region: "CABEZA", code: "CRANE_FRN", name: "CRANE,FRN", modality: "CR" },
  { region: "CABEZA", code: "CRANEO_LAT", name: "CRANEO,LAT", modality: "CR" },
  { region: "CABEZA", code: "TOWNE", name: "TOWNE", modality: "CR" },
  { region: "CABEZA", code: "HIRTZ_CRANEO_AXIAL", name: "HIRTZ, CRANEO AXIAL", modality: "CR" },
  { region: "CABEZA", code: "SCHULLER", name: "SCHULLER", modality: "CR" },
  { region: "CABEZA", code: "STENVERS", name: "STENVERS", modality: "CR" },
  { region: "CABEZA", code: "SENOS_PARANASALES_FRN", name: "SENOS PARANASALES, FRN", modality: "CR" },
  { region: "CABEZA", code: "WATERS", name: "WATERS", modality: "CR" },
  { region: "CABEZA", code: "CALDWELL", name: "CALDWELL", modality: "CR" },
  { region: "CABEZA", code: "HUESO_NASAL_LAT", name: "HUESO NASAL LAT.", modality: "CR" },
  { region: "CABEZA", code: "HUESO_NASAL_AXL", name: "HUESO NASAL AXL.", modality: "CR" },
  { region: "CABEZA", code: "ARCO_ZIGOMATICO_AXL", name: "ARCO ZIGOMATICO AXL", modality: "CR" },
  { region: "CABEZA", code: "ARCO_ZIGOMATICO_LAT", name: "ARCO ZIGOMATICO,LAT", modality: "CR" },
  { region: "CABEZA", code: "CEFALOGRAFIA", name: "CEFALOGRAFIA", modality: "CR" },

  // Pediátrico (botón verde en consola)
  { region: "CABEZA", code: "CRANEO_PEDIATRICO", name: "CRANEO PEDIATRICO", modality: "CR" },
];