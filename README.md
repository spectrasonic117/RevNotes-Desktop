# RevNotes para macOS

RevNotes es una aplicación de escritorio para tomar notas con formato enriquecido y organizarlas en carpetas. Usa Wails v3 con Go y TypeScript. El editor, sus estilos y sus fuentes se incluyen en el `.app`: las notas locales no necesitan conexión. Las imágenes y los videos enlazados a sitios externos sí pueden requerirla.

## Compilar el `.app` para Apple Silicon

Requisitos: una Mac con Apple Silicon, las herramientas de línea de comandos de Xcode, Go 1.26 o posterior, Bun y el CLI de Wails v3.1.0 en `PATH`.

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
bun install --frozen-lockfile
bun run build
```

El resultado es [`release/RevNotes.app`](release/RevNotes.app). Ábrelo desde Finder. Es un bundle `arm64` con firma local ad hoc, sin firma Developer ID ni notarización.

## Notas de la versión Electron

RevNotes sigue leyendo y escribiendo las notas `.txt` en `~/Documents/RevNotes/RevNotes-Folders`. No requiere importar, copiar ni convertir las notas. Conserva una copia de seguridad y evita que ambas versiones editen la misma nota a la vez.

## Ejecutar y verificar

```bash
bun run start                                # Arranque de desarrollo
bun run start -- -notes-dir "$(mktemp -d)"    # Datos de prueba aislados
bun run typecheck                            # Después de generar bindings con bun run bindings (o de compilar)
bun test                                     # Autoguardado y renombrado
go test ./...                                # Almacenamiento (después de compilar)
```

Después de compilar, `go test ./...` comprueba el almacenamiento y la lectura de notas existentes. Para probar el ejecutable sin abrir tus notas reales, ejecuta `release/RevNotes.app/Contents/MacOS/RevNotes -notes-dir "$(mktemp -d)"`.

ISC © Neiver Peralta / **Revien**
