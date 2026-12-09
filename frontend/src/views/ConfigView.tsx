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
    </div>
  );
}
