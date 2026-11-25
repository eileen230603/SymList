# SymList (DICOM MWL)

MVP: React+TS frontend, Go backend/API, SQLite, integración EMR/RIS (REST/FHIR + simulado) y servidor DICOM MWL vía DCMTK `wlmscpfs`.

## Requisitos
- Go, Node/npm
- DCMTK (`wlmscpfs`, `findscu`) en PATH para C-FIND

## Estructura
- `backend/`: API REST Go, SQLite (`data/symphony.db`), generación MWL (`mwl/*.wl`)
- `frontend/`: UI React+TypeScript
- `ris-simulado/`: servidor RIS independiente con órdenes ficticias
- `mwl/`: directorio de worklist servido por `wlmscpfs`
- `data/`: base de datos local

## Arranque
1. Backend (genera `mwl/*.wl`, inicia API en `:8081` e intenta iniciar `wlmscpfs` con AE Title/puerto configurados):
   ```powershell
   cd backend
   go run .
   ```
2. Frontend (dev server con proxy a `:8081`):
   ```powershell
   cd frontend
   npm ci
   npm run dev
   ```
3. Abrir la URL que muestre Vite (ej. `http://localhost:5173`).

## RIS simulado independiente

Desde `ris-simulado`, ejecuta `go run .`. En SymList guarda `http://[::1]:8082/api/appointments` como URL EMR/RIS, desmarca «Usar datos simulados» y pulsa «Sincronizar». El RIS también ofrece un Bundle FHIR R4 en `http://[::1]:8082/fhir/Appointment`.

## Uso rápido
- Configurar URL EMR/RIS, AE Title y puerto DICOM en la UI y guardar.
- "Consultar / Sincronizar EMR/RIS": usa datos simulados si "Usar datos simulados" está activo o la URL está vacía; si no, consulta la URL (JSON simple o FHIR Bundle).
- CRUD de procedimientos desde la UI. `AccessionNumber` es único (sin duplicados).
- Al crear, editar, eliminar o sincronizar se regeneran los archivos `.wl` en `mwl/<AE Title>/`.

## Prueba C-FIND con `findscu` (DCMTK)
Con el backend ejecutándose (y `wlmscpfs` activo en el puerto configurado, por defecto 104), realizar una consulta MWL:

```powershell
# 1) Sincronizar datos simulados desde la UI o API
curl -Method POST http://localhost:8081/api/sync

# 2) Verificar que wlmscpfs está escuchando (ajustar puerto si se cambió)
# 3) C-FIND MWL (puede requerir ejecutar terminal como administrador si el puerto es 104)
findscu -v -W -k "ScheduledProcedureStepSequence[0].Modality=CT" -k "PatientName=" -k "PatientID=" -k "AccessionNumber=" -k "ScheduledProcedureStepSequence[0].ScheduledProcedureStepStartDate=" localhost 104
```

Notas:
- Ajustar `localhost 104` al host/puerto configurados. Si el AE Title del SCP es relevante en su entorno, puede especificarse según su versión de DCMTK/configuración (`wlmscpfs` acepta asociaciones entrantes y sirve el directorio configurado).
- Los archivos MWL generados son DICOM Part 10 (SOP Class Modality Worklist Information Model - FIND).
- Si `wlmscpfs` no está instalado, la API/UI siguen funcionando; instale DCMTK para habilitar C-FIND.
