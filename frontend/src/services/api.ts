import type {
  ApiKey,
  CreatedApiKey,
  Config,
  Procedure,
  Projection,
  StudyCatalog,
  TagCatalog,
} from "../types/symList";

export async function request<T>(
  url: string,
  method = "GET",
  body?: unknown,
): Promise<T> {
  const res = await fetch(url, {
    method,
    ...(body === undefined
      ? {}
      : {
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(body),
        }),
  });
  if (!res.ok) {
    const data = await res.json().catch(() => ({}));
    throw new Error(data.tag && data.vr ? data.error + " · " + data.tag + " · " + data.vr : data.error || "HTTP " + res.status);
  }
  return (res.status === 204 ? undefined : await res.json()) as T;
}

// Procedimientos
export const getProcedures = () => request<Procedure[]>("/api/procedures");
export const getDICOMTags = () => request<TagCatalog>("/api/dicom/tags");

export const saveProcedure = (
  payload: Procedure,
  editingId?: number | null,
) =>
  request<Procedure | void>(
    editingId == null ? "/api/procedures" : `/api/procedures/${editingId}`,
    editingId == null ? "POST" : "PUT",
    payload,
  );

export const deleteProcedure = (id: number) =>
  request<void>(`/api/procedures/${id}`, "DELETE");

// Proyecciones
export const getProjections = () => request<Projection[]>("/api/projections");

export const createProjection = (payload: Omit<Projection, "id">) =>
  request<Projection>("/api/projections", "POST", payload);

// Catálogo de estudios
export const getStudies = () => request<StudyCatalog[]>("/api/studies");

export const saveStudy = (
  payload: StudyCatalog,
  editingId?: number | null,
) =>
  request<StudyCatalog | void>(
    editingId == null ? "/api/studies" : `/api/studies/${editingId}`,
    editingId == null ? "POST" : "PUT",
    payload,
  );

export const deleteStudy = (id: number) =>
  request<void>(`/api/studies/${id}`, "DELETE");

// Configuración y sincronización
export const getConfig = () => request<Config>("/api/config");

export const getApiKeys = () => request<ApiKey[]>("/api/api-keys/managed");

export const createApiKey = (name: string, scope: ApiKey["scope"]) =>
  request<CreatedApiKey>("/api/api-keys/managed", "POST", { name, scope });

export const deleteApiKey = (id: number) =>
  request<void>(`/api/api-keys/managed/${id}`, "DELETE");

export const updateConfig = (payload: Config) =>
  request<Config>("/api/config", "PUT", payload);

export const syncWorklist = () =>
  request<{ synced: number; sourceSimulated: boolean }>("/api/sync", "POST");
