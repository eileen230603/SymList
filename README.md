# SymList (DICOM MWL)

Lista de trabajo DICOM con interfaz React, API Go, almacenamiento SQLite, integración EMR/RIS y servicio C-FIND mediante DCMTK.

## Despliegue

Requiere Go 1.26.7, Node.js 22.23.2 con npm y DCMTK con `wlmscpfs` en el PATH de la cuenta de servicio. Usa una sola instancia por directorio de estado.

Desde la raíz del repositorio en PowerShell:

```powershell
Push-Location frontend
npm ci
npm run build
Pop-Location

Push-Location backend
go build -buildvcs=false -o ../symlist.exe .
Pop-Location

$env:SYMLIST_FRONTEND_DIR = Join-Path $PWD.Path 'frontend/dist'
$env:SYMLIST_STATE_DIR = 'C:\SymListEstado'
.\symlist.exe
```

Reserva un directorio de estado persistente y vacío para el primer arranque. Da acceso a la cuenta de servicio mediante ACL del sistema operativo. SymList crea `data/symphony.db` y genera `mwl/<AE Title>/` a partir de la base. Si ya tienes datos clínicos, prepara una copia coherente de SQLite y revisa órdenes y configuración antes de migrarla. Con el servicio detenido puedes respaldar el directorio `data` completo. Configura el supervisor del sistema para reiniciar el proceso si termina.

La UI y la API responden en `http://127.0.0.1:8081`. Para acceso desde otros equipos, usa un proxy HTTPS en el mismo host. Requiere autenticación de operadores en el proxy para toda la interfaz y su API. Conserva el encabezado `Host` público. Para integraciones, habilita exclusivamente las rutas y métodos necesarios de `GET /api/worklist` y `POST /api/orders`, protegidos por sus respectivas claves. Genera las claves de integración desde **Claves de API**.

En **Configuración DICOM y EMR**, guarda el AE Title y el puerto que usarán las modalidades. Restringe el puerto DICOM mediante el firewall a las modalidades autorizadas de la red clínica. Comprueba el estado DICOM en la UI y valida C-FIND con el AE Title configurado antes de habilitar las modalidades.

Si el RIS ofrece una fuente de consulta compatible, guarda su URL y pulsa **Consultar / Sincronizar EMR/RIS**. Verifica el mapeo de campos, horarios y estación con el proveedor antes de activar el flujo. Los RIS que envían órdenes pueden utilizar `POST /api/orders`. Sin URL, la sincronización devuelve un error de configuración.

## Desarrollo

Desde `backend`, ejecuta `go run .`. Desde `frontend`, ejecuta `npm ci` y `npm run dev`. Vite redirige `/api` al backend local. Para validar cambios ejecuta `go test ./...` en el backend y `npm run lint` y `npm run build` en el frontend.

## API de consulta del Worklist

1. En **Claves de API**, indica un nombre, selecciona **Consultar Worklist** y pulsa **Generar clave**.
2. Copia la clave mientras está visible y guárdala en el gestor de secretos. Está activa de inmediato.
3. Configura la aplicación externa con la clave. En PowerShell, con el secreto cargado en el entorno del cliente, consulta:

```powershell
Invoke-RestMethod -Uri 'http://localhost:8081/api/worklist' -Headers @{ 'X-API-Key' = $env:SYMLIST_WORKLIST_API_KEY }
```

`200` devuelve una lista JSON de los procedimientos del Worklist, incluida una lista vacía cuando no hay registros. `401` indica una clave ausente o incorrecta y `503` indica que el servidor aún no tiene configurada la clave de lectura. Usa una clave distinta de `SYMLIST_API_KEY`, que autoriza el ingreso de órdenes.

Para acceso externo, publica únicamente `GET /api/worklist` mediante un proxy HTTPS. Mantén las rutas internas de la UI, entre ellas `/api/procedures`, en la red de confianza.

## API receptora de órdenes

### Generar y configurar la API key

En **Claves de API**, indica un nombre, selecciona **Registrar órdenes** y pulsa **Generar clave**. Copia el secreto y configúralo en el cliente autorizado. Usa HTTPS fuera de localhost.

Puedes generar varias claves por permiso. Las claves de la tabla siguen activas tras reiniciar SymList. Para rotar una, genera una nueva, actualiza el cliente y elimina la anterior desde la tabla.

Las claves configuradas mediante `SYMLIST_WORKLIST_API_KEY` y `SYMLIST_API_KEY` siguen vigentes mientras estén definidas en el entorno del servidor. Para revocarlas, retíralas del entorno y reinicia SymList. Mantén las rutas de administración de claves detrás de la misma autenticación de operadores que la interfaz.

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

## Prueba C-FIND con DCMTK

Registra una orden de validación autorizada en un entorno de aceptación. Sustituye el AE Title, host y puerto por los valores configurados.

```powershell
findscu -v -W -aec SYMPHONYMWL -k "PatientName=" -k "PatientID=" -k "AccessionNumber=" -k "ScheduledProcedureStepSequence[0].Modality=" 127.0.0.1 104
```

Comprueba que el equipo recibe la orden y que presenta correctamente los campos DICOM. Si el proceso `wlmscpfs` falla, la UI y la API siguen disponibles y el estado DICOM se muestra como inactivo.
