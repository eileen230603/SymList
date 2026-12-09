import { useEffect, useState, type FormEvent } from "react";
import { createApiKey, deleteApiKey, getApiKeys } from "../services/api";
import type { ApiKey, CreatedApiKey } from "../types/symList";

const permissions = {
  worklist: { label: "Consultar Worklist", endpoint: "GET /api/worklist" },
  orders: { label: "Registrar órdenes", endpoint: "POST /api/orders" },
};

export function ApiKeysView() {
  const [keys, setKeys] = useState<ApiKey[]>([]);
  const [name, setName] = useState("");
  const [scope, setScope] = useState<ApiKey["scope"]>("worklist");
  const [created, setCreated] = useState<CreatedApiKey | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [copyStatus, setCopyStatus] = useState("");

  useEffect(() => {
    let active = true;
    void getApiKeys()
      .then((data) => { if (active) setKeys(data); })
      .catch(() => { if (active) setError("No se pudieron cargar las claves."); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, []);

  async function generate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy || loading || created) return;
    setBusy(true);
    setError("");
    try {
      const { secret, ...key } = await createApiKey(name.trim(), scope);
      setKeys((current) => [key, ...current]);
      setCreated({ ...key, secret });
      setCopyStatus("");
      setName("");
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "No se pudo generar la clave.");
    } finally {
      setBusy(false);
    }
  }

  async function remove(key: ApiKey) {
    if (busy || !window.confirm(`¿Eliminar la clave «${key.name}» (${key.prefix}…)? La integración que la use perderá el acceso.`)) return;
    setBusy(true);
    setError("");
    try {
      await deleteApiKey(key.id);
      setKeys((current) => current.filter((item) => item.id !== key.id));
      if (created?.id === key.id) setCreated(null);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "No se pudo eliminar la clave.");
    } finally {
      setBusy(false);
    }
  }

  async function copyKey(secret: string) {
    try {
      await navigator.clipboard.writeText(secret);
      setCopyStatus("Clave copiada.");
    } catch {
      setCopyStatus("Selecciona la clave para copiarla manualmente.");
    }
  }

  return (
    <div className="api-keys">
      <form className="card panel api-key-form" onSubmit={(event) => void generate(event)}>
        <label>
          Nombre de la clave (opcional)
          <input value={name} onChange={(event) => setName(event.target.value)} maxLength={80} />
        </label>
        <label>
          Permiso
          <select value={scope} onChange={(event) => setScope(event.target.value as ApiKey["scope"])}>
            <option value="worklist">Consultar Worklist</option>
            <option value="orders">Registrar órdenes</option>
          </select>
        </label>
        <button className="primary" type="submit" disabled={busy || loading || !!created}>Generar clave</button>
      </form>

      {error && <p className="notice error" role="alert">{error}</p>}
      {created && (
        <section className="card panel api-key-setup" aria-label="Clave generada">
          <label htmlFor="created-api-key">Clave de {created.name}</label>
          <p className="muted">Cópiala ahora y úsala en el encabezado <code>X-API-Key</code>. Solo se muestra una vez.</p>
          <div className="api-key-field">
            <input id="created-api-key" value={created.secret} readOnly autoComplete="off" spellCheck={false}
              onFocus={(event) => event.currentTarget.select()} />
            <button className="primary" type="button" onClick={() => void copyKey(created.secret)}>Copiar clave</button>
            <button className="secondary" type="button" onClick={() => setCreated(null)}>Cerrar</button>
          </div>
          {copyStatus && <p className="muted" role="status">{copyStatus}</p>}
        </section>
      )}

      <div className="card panel table-scroll" aria-busy={loading}>
        <table className="api-key-table" aria-label="Claves de API activas">
          <thead>
            <tr><th>Nombre</th><th>Permiso</th><th>Clave</th><th>Creación</th><th>Acciones</th></tr>
          </thead>
          <tbody>
            {keys.map((key) => (
              <tr key={key.id}>
                <td>{key.name}</td>
                <td>{permissions[key.scope].label}<br /><code>{permissions[key.scope].endpoint}</code></td>
                <td><code>{key.prefix}…</code></td>
                <td><time dateTime={key.createdAt}>{new Date(key.createdAt).toLocaleString("es-BO")}</time></td>
                <td><button className="text-button danger" type="button" disabled={busy}
                  aria-label={`Eliminar clave ${key.name} (${key.prefix})`} onClick={() => void remove(key)}>Eliminar</button></td>
              </tr>
            ))}
            {keys.length === 0 && <tr><td colSpan={5}>{loading ? "Cargando claves…" : error ? "Claves no disponibles." : "Todavía no hay claves generadas."}</td></tr>}
          </tbody>
        </table>
      </div>
    </div>
  );
}
