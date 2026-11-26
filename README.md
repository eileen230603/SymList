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

## API receptora de órdenes

Define `SYMLIST_API_KEY` en el entorno del backend antes de arrancarlo. Envía `POST http://localhost:8081/api/orders` con `X-API-Key` y `Content-Type: application/json`. Usa HTTPS al enviar datos reales fuera de localhost.

```json
{
  "patientId": "TEST-1",
  "firstNames": "Ana María",
  "lastNames": "Pérez Rojas",
  "birthDate": "19900421",
  "sex": "F",
  "modality": "DX",
  "scheduledDate": "20261126",
  "scheduledTime": "093000",
  "procedureDescription": "Radiografía de tórax",
  "scheduledStationAETitle": "FCR-CSL"
}
```

- Todos los campos son cadenas. `birthDate` y `sex` se pueden omitir. Las fechas usan `YYYYMMDD` y la fecha de nacimiento debe ser anterior o igual a la del estudio. La hora local del estudio usa `HHMMSS` y `sex` admite `F`, `M` u `O`.
- El backend recorta espacios externos y guarda el nombre en DICOM PN como `Pérez Rojas^Ana María`. El nombre combinado, el ID y la descripción admiten hasta 64 caracteres cada uno. La modalidad acepta letras ASCII, dígitos y guion bajo. El AE Title de la estación admite hasta 16 caracteres ASCII imprimibles y se toma de la orden.
- Envía un solo objeto de hasta 16 KiB. Los campos desconocidos se rechazan. Si omites `accessionNumber`, el servidor genera una cadena de 10 dígitos a partir del Unix timestamp en segundos.
- Puedes enviar un `accessionNumber` propio como cadena. Se conserva tal cual si contiene únicamente letras ASCII y dígitos. El máximo es 10 caracteres por defecto. Configura `SYMLIST_ACCESSION_MAX_LENGTH` entre 10 y 16 para ampliar el límite dentro del máximo DICOM. El número automático siempre tiene 10 dígitos.
- `201` confirma la inserción. SQLite asegura la unicidad incluso con solicitudes concurrentes. Un número repetido devuelve `409`. Si el número automático ya se usó en ese segundo, el servidor devuelve `409` con `Retry-After: 1` para que el cliente reintente.

```json
{"status":"success","id":1,"accessionNumber":"1795685400"}
```

Los errores devuelven `{"status":"failed","error":"..."}`. `400` indica JSON incorrecto o campos desconocidos, `401` una API Key ausente o incorrecta, `422` datos inválidos y `409` un Accession Number duplicado. También se usa `405` para otro método, `415` para un tipo de contenido incorrecto, `503` para configuración no disponible y `500` si falla la persistencia. Solo las órdenes guardadas activan la regeneración de la worklist.

Cuando el rechazo se puede atribuir a un campo, la respuesta incluye su nombre JSON en `field`. Ejemplo de respuesta `422`:

```json
{"status":"failed","field":"birthDate","error":"birthDate must not be after scheduledDate"}
```

Desde `backend`, ejecuta `go test ./...` para probar el contrato con SQLite temporal, solicitudes inválidas y órdenes concurrentes.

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
