import { useState } from "react";
import type { Config } from "../types/symList";

type ConfigViewProps = {
  config: Config;
  busy: boolean;
  onChange: (next: Config) => void;
  onSave: () => void;
};

export function ConfigView({
  config,
  busy,
  onChange,
  onSave,
}: ConfigViewProps) {
  const [generatedKey, setGeneratedKey] = useState("");

  function generateApiKey() {
    const bytes = crypto.getRandomValues(new Uint8Array(32));
    setGeneratedKey(btoa(String.fromCharCode(...bytes)));
  }

  return (
    <div className="config-panels">
      <section className="card panel" aria-labelledby="config-title">
        <h2 id="config-title">Configuración DICOM y EMR</h2>
        <p className="muted">
          Ajusta los parámetros de conexión de la lista de trabajo.
        </p>
        <div className="field-grid">
          <div className="field-item">
            <label>
              EMR / RIS URL
              <input
                placeholder="http://localhost:8080/orders"
                value={config.emrUrl}
                onChange={(e) => onChange({ ...config, emrUrl: e.target.value })}
              />
            </label>
          </div>
          <div className="field-item">
            <label>
              AE Title
              <input
                value={config.aeTitle}
                onChange={(e) =>
                  onChange({
                    ...config,
                    aeTitle: e.target.value.toUpperCase(),
                  })
                }
              />
            </label>
          </div>
          <div className="field-item">
            <label>
              Puerto DICOM
              <input
                type="number"
                value={config.dicomPort}
                onChange={(e) =>
                  onChange({
                    ...config,
                    dicomPort: Number(e.target.value) || 104,
                  })
                }
              />
            </label>
          </div>
          <div className="field-item">
            <label className="check">
              <input
                type="checkbox"
                checked={config.useSimulated}
                onChange={(e) =>
                  onChange({ ...config, useSimulated: e.target.checked })
                }
              />
              Usar datos simulados al sincronizar
            </label>
          </div>
        </div>
        <div className="panel-actions">
          <button
            className="primary"
            disabled={busy}
            type="button"
            onClick={onSave}
          >
            Guardar configuración
          </button>
        </div>
      </section>
      <section className="card panel" aria-labelledby="api-key-title">
        <div className="api-key-header">
          <h2 id="api-key-title">API del Worklist</h2>
          <button className="secondary" type="button" onClick={generateApiKey}>
            Generar API key
          </button>
        </div>
        {generatedKey && (
          <div className="field-grid api-key-result">
            <label className="full-width">
              API key generada
              <input
                value={generatedKey}
                readOnly
                autoComplete="off"
                onFocus={(e) => e.currentTarget.select()}
                aria-describedby="api-key-hint"
              />
              <span className="muted" id="api-key-hint">
                Copia la clave y configúrala en <code>SYMLIST_WORKLIST_API_KEY</code> al iniciar el backend. La otra app la envía en <code>X-API-Key</code> al consultar <code>GET /api/worklist</code>.
              </span>
            </label>
          </div>
        )}
      </section>
    </div>
  );
}
