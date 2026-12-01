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

## API de consulta del Worklist

1. En SymList, abre **Configuración → API del Worklist** y pulsa **Generar API key**.
2. Guarda la clave en el gestor de secretos y configúrala como `SYMLIST_WORKLIST_API_KEY` en el entorno del backend. Reinicia el backend para aplicarla.
3. Configura la aplicación externa con la misma clave. En PowerShell, con ese secreto cargado en el entorno del cliente, consulta:

```powershell
Invoke-RestMethod -Uri 'http://localhost:8081/api/worklist' -Headers @{ 'X-API-Key' = $env:SYMLIST_WORKLIST_API_KEY }
```

`200` devuelve una lista JSON de los procedimientos del Worklist, incluida una lista vacía cuando no hay registros. `401` indica una clave ausente o incorrecta y `503` indica que el servidor aún no tiene configurada la clave de lectura. Usa una clave distinta de `SYMLIST_API_KEY`, que autoriza el ingreso de órdenes.

Para acceso externo, publica únicamente `GET /api/worklist` mediante un proxy HTTPS. Mantén las rutas internas de la UI, entre ellas `/api/procedures`, en la red de confianza.

## API receptora de órdenes

### Generar y configurar la API key

Desde la raíz del repositorio, usa PowerShell para generar una clave aleatoria de 256 bits y arrancar el backend con ella en la misma sesión. El comando de generación guarda la clave en el entorno del proceso sin imprimirla.

```powershell
$bytes = New-Object byte[] 32
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
try { $rng.GetBytes($bytes) } finally { $rng.Dispose() }
$env:SYMLIST_API_KEY = [Convert]::ToBase64String($bytes)
Set-Location backend
go run .
```

Para conservar la misma clave entre reinicios, guárdala en el gestor de secretos del entorno e inyéctala al arrancar el backend y el cliente autorizado. Mantén una clave distinta por ambiente y fuera del repositorio, del frontend y de los logs. Usa HTTPS fuera de localhost.

El backend admite una clave activa por instancia para `POST /api/orders`. Para rotarla, genera otra, actualiza el secreto del servidor, reinicia el backend y configura el cliente con la clave nueva. La clave anterior devolverá `401` después del cambio.

### Enviar una orden de prueba

Guarda el JSON de ejemplo como `orden-prueba.json`. Desde una terminal con la misma clave cargada en `SYMLIST_API_KEY`, ejecuta:

```powershell
Invoke-RestMethod -Method Post -Uri 'http://localhost:8081/api/orders' `
  -Headers @{ 'X-API-Key' = $env:SYMLIST_API_KEY } `
  -ContentType 'application/json' -InFile 'orden-prueba.json'
```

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
  "referringPhysicianName": "Pérez Rojas^Ana",
  "scheduledStationAETitle": "FCR-CSL"
}
```

- Los campos del ejemplo son cadenas. `birthDate`, `sex` y `referringPhysicianName` se pueden omitir. Las fechas usan `YYYYMMDD` y la fecha de nacimiento debe ser anterior o igual a la del estudio. `sex` admite `F`, `M` u `O`.
- `referringPhysicianName` identifica al profesional que deriva al paciente. Si está presente, acepta un nombre DICOM PN de hasta 64 caracteres, por ejemplo `Pérez Rojas^Ana`, y se escribe como `(0008,0090)` en la Worklist. Se puede editar en el formulario de procedimientos.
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
{"status":"failed","field":"birthDate","tag":"(0010,0030)","vr":"DA","error":"birthDate must not be after scheduledDate"}
```

Desde `backend`, ejecuta `go test ./...` para probar el contrato con SQLite temporal, solicitudes inválidas y órdenes concurrentes. Ejecuta `go test ./api -run '^TestReceiveOrders$' -count=1` para verificar el ingreso de órdenes, incluyendo los casos de clave válida, incorrecta, ausente y sin configuración en el servidor. Las pruebas usan su propia clave y no requieren iniciar el servicio.

### Mapeo DICOM Modality Worklist

El formulario, la validación y el generador comparten el diccionario `backend/models/dictionary.go`. `GET /api/dicom/tags` publica el tag, keyword, VR, VM, presencia, reglas de cada VR, valores admitidos y secuencias contenedoras. Los límites de ítems de una secuencia son independientes de su VM.

| Campo JSON | Tag · palabra clave · VR |
| --- | --- |
| `lastNames` + `firstNames` | (0010,0010) · PatientName · PN |
| `patientId` | (0010,0020) · PatientID · LO |
| `birthDate` | (0010,0030) · PatientBirthDate · DA |
| `sex` | (0010,0040) · PatientSex · CS |
| `accessionNumber` | (0008,0050) · AccessionNumber · SH |
| `studyInstanceUID` | (0020,000D) · StudyInstanceUID · UI |
| `requestedProcedureId` | (0040,1001) · RequestedProcedureID · SH |
| `procedureDescription` | (0032,1060) · RequestedProcedureDescription · LO |
| `referringPhysicianName` | (0008,0090) · ReferringPhysicianName · PN |
| `requestedProcedurePriority` | (0040,1003) · RequestedProcedurePriority · SH |
| `modality` | (0008,0060) · Modality · CS |
| `scheduledDate` | (0040,0002) · ScheduledProcedureStepStartDate · DA |
| `scheduledTime` | (0040,0003) · ScheduledProcedureStepStartTime · TM |
| `scheduledStationAETitle` | (0040,0001) · ScheduledStationAETitle · AE |
| `scheduledProcedureStepId` | (0040,0009) · ScheduledProcedureStepID · SH |
| `scheduledProcedureStepDescription` | (0040,0007) · ScheduledProcedureStepDescription · LO |

Las órdenes nuevas requieren ID y nombre del paciente, modalidad, fecha, hora y estación programadas. El tiempo admite `HH`, `HHMM` o `HHMMSS[.ffffff]`. El UID del estudio se genera y almacena al omitirlo. Los identificadores del procedimiento y del paso usan el Accession Number por defecto. La prioridad, si se envía, admite `STAT`, `HIGH`, `ROUTINE`, `MEDIUM` o `LOW`. La descripción de la orden se usa también para el paso si este carece de descripción propia.

- `requestedProcedureCode` es un objeto opcional y se escribe como el único ítem de **Requested Procedure Code Sequence** `(0032,1064)`.
- `scheduledProtocolCodes` es una lista opcional de protocolos o proyecciones. Se escribe como **Scheduled Protocol Code Sequence** `(0040,0008)`, dentro del único ítem de **Scheduled Procedure Step Sequence** `(0040,0100)`. Cada código tiene `codeValue` (0008,0100 · SH), `codingSchemeDesignator` (0008,0102 · SH), `codeMeaning` (0008,0104 · LO) y, opcionalmente, `codingSchemeVersion` (0008,0103 · SH). Envía los valores acordados entre el centro y la modalidad. SymList no asigna códigos de protocolo.
- El catálogo de estudios y proyecciones conserva sus asociaciones en SQLite. Para transmitir un código del catálogo por DICOM, indícalo en los campos de códigos DICOM con el esquema acordado para el equipo.
- `referencedStudies` es una lista opcional para **Referenced Study Sequence** `(0008,1110)`. Cada elemento contiene los UID de una instancia que ya existe, `referencedSOPClassUID` (0008,1150 · UI) y `referencedSOPInstanceUID` (0008,1155 · UI). Una orden sin referencias genera una secuencia vacía.
- Una orden necesita descripción o código del procedimiento. El paso necesita una descripción propia, la descripción de la orden o al menos un código de protocolo. Un error en una secuencia puede indicar una ruta como `scheduledProtocolCodes[0].codeValue`.

Referencias del estándar [PS3.4, tabla K.6-1](https://dicom.nema.org/medical/dicom/current/output/chtml/part04/sect_K.6.html) y [PS3.5, representaciones de valor](https://dicom.nema.org/medical/dicom/current/output/chtml/part05/sect_6.2.html).

### Inspeccionar un archivo Worklist

En **Worklist**, usa **Ver datos DICOM** en la fila del procedimiento. Se lee el archivo generado, se muestran sus valores y VR reales, y se pueden expandir sus secuencias o buscar por tag o keyword. Los errores indican dónde falló la lectura o la validación de los elementos soportados.

`GET /api/procedures/{id}/dicom` devuelve `elements` con `items` anidados y `errors` con tag, ruta y mensaje cuando se conocen. Lee DICOM Part 10 en Explicit VR Little Endian, el formato generado por SymList. Si el archivo falta, devuelve `404`. Si el Accession Number o el UID del archivo no corresponden al procedimiento, devuelve `409`. La consulta no regenera archivos ni modifica SQLite.

El diccionario usa las palabras clave, VR y VM de [DICOM PS3.6](https://dicom.nema.org/medical/dicom/current/output/chtml/part06/chapter_6.html).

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
