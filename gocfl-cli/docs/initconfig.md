# `gocfl initconfig` — Defaults, Script Extraction, and Autoconfig

`gocfl initconfig` generates a local TOML configuration file and optionally extracts:

1. **Default OCFL extension `config.json` templates** from every registered extension implementing `extension.DefaultConfigProvider`
2. **Helper scripts** from extensions implementing `extension.InitializableConfig`
3. **Host-probed runtime settings** from extensions implementing `extension.Autoconfigurable`

## Usage & Flags

```sh
gocfl initconfig [path to config folder] [flags]
```

If no path argument is supplied (and `InitConfig.ConfigFolder` is empty), an interactive prompt asks whether to use `~/.gocfl`, the current directory, or a custom path.

| Flag | Purpose |
| --- | --- |
| `--profile` | Select a built-in extension profile (`default`, `full`, `minimal`) defined under `internal/profiles/*.toml`. Sets `[defaultextensions]` and profile parameters; aborts if an explicit or auto-discovered external TOML file defines overlapping keys. |
| `--toml` | File name or path for the generated TOML config (relative to config folder or absolute). |
| `--extension-folder` | Target folder for extracted `storageroot/` and `object/` default extension configs. |
| `--script-folder` | Target folder for helper scripts extracted by `InitializableConfig` extensions. |
| `--extensions` | Copy embedded `data/defaults/` templates into `--extension-folder` using the lists from `[defaultextensions]` (`storageroot` / `object`). |
| `--storageroot-extensions` | Comma-separated list of storage root default extensions to extract (use `*` for all). Overrides `[defaultextensions].storageroot`. |
| `--object-extensions` | Comma-separated list of object default extensions to extract (use `*` for all). Overrides `[defaultextensions].object`. |
| `--scripts` | Run `InitializableConfig.InitConfig(scriptFolder, logger)` to extract helper scripts. When `false`, extensions such as `NNNN-thumbnail` fall back to `Autoconfig` without extracting scripts. |
| `--fullconfig` | Marshal the full `conf` struct instead of the minimal `miniConfig`. |

## Execution Flow

```mermaid
flowchart TD
    START["gocfl initconfig [path]"]
    FLAGS["Apply CLI flags via doInitConfigConf()"]
    FOLDER["Resolve configFolder, scriptFolder,\nextensionFolder, tomlPath"]
    EXT_Q{"--extensions\nenabled?"}
    COPY["writeDefaultExtensionConfigs()\nIterate extension.GetRegisteredExtensions\nDeduplicate by Name\nWalk DefaultConfigProvider.GetDefaultConfigs()"]
    SET_EXT["Use [defaultextensions]\nstorageroot and object lists"]
    RUN_INIT["runExtensionsInitConfig(scriptFolder, scripts, newMiniConfig, log)"]
    MARSHAL{"--fullconfig?"}
    FULL["toml.Marshal(conf)"]
    MINI["toml.Marshal(miniConfig)"]
    WRITE["Write TOML file"]

    START --> FLAGS --> FOLDER --> EXT_Q
    EXT_Q -- "yes" --> COPY --> SET_EXT --> RUN_INIT
    EXT_Q -- "no" --> RUN_INIT
    RUN_INIT --> MARSHAL
    MARSHAL -- "yes" --> FULL --> WRITE
    MARSHAL -- "no" --> MINI --> WRITE
```

## Decision Logic in `runExtensionsInitConfig`

```mermaid
flowchart TD
    LOOP["For each reg in extension.GetRegisteredExtensions(log)"]
    IC_CHK{"initScripts == true\nand implements\nInitializableConfig?"}
    RUN_IC["res = ic.InitConfig(scriptFolder, log)"]
    AC_CHK{"res == nil\nand implements\nAutoconfigurable?"}
    SHOULD{"Should run?\n- indexer: runIndexerAutoconfig\n- thumbnail: conf.Autoconfig || !initScripts\n- others: conf.Autoconfig"}
    RUN_AC["res = ac.Autoconfig(log)"]
    LOG["logAutoconfigNotices(reg.Name, res.Notices, log)"]
    APPLY["applyExtensionMiniConfig(prefix, res.Values, target)"]
    THUMB_SYNC{"reg.Name ==\nNNNN-thumbnail?"}
    SYNC["applyThumbnailConfig(conf.Thumbnail, res.Values)\n(keeps --fullconfig in sync)"]

    LOOP --> IC_CHK
    IC_CHK -- "yes" --> RUN_IC --> LOG
    IC_CHK -- "no" --> AC_CHK
    AC_CHK -- "yes" --> SHOULD
    AC_CHK -- "no" --> LOOP
    SHOULD -- "yes" --> RUN_AC --> LOG
    SHOULD -- "no" --> LOOP
    LOG --> APPLY --> THUMB_SYNC
    THUMB_SYNC -- "yes" --> SYNC --> LOOP
    THUMB_SYNC -- "no" --> LOOP
```

## TOML Key Prefixes and Type Conversion

When merging `AutoconfigResult.Values` into the TOML `miniConfig`:

| Extension Name | TOML Prefix |
| --- | --- |
| `NNNN-thumbnail` | `thumbnail.` |
| `NNNN-indexer` | `indexer.` |
| Any other extension | `<extensionName>.` |

`applyExtensionMiniConfig` converts string values back into typed TOML values:

- `"true"` / `"false"` become native TOML booleans.
- For `thumbnail.*`, keys ending in `.mime` or `.pronoms` are parsed into `[]string`.

For `--fullconfig`, `applyThumbnailConfig` also writes discovered thumbnail functions (`command`, `id`, `title`, `pronoms`, `mime`, `timeout`) back into `conf.Thumbnail.Function`.

## Diagnostic Notices

Extensions return structured `extension.ConfigNotice` entries inside `AutoconfigResult.Notices`. `logAutoconfigNotices` maps each notice level directly to the logger:

| `NoticeLevel` | Logger Method | Typical Cause |
| --- | --- | --- |
| `info` | `log.Info()` | Fallback to built-in Siegfried signatures when `~/siegfried/default.sig` is absent. |
| `warning` | `log.Warn()` | Missing `ffprobe` / ImageMagick, unreachable Apache Tika endpoint, or removed thumbnail function. |
| `error` | `log.Error()` | Component-specific failure during script or function initialization. |

Example output:

```text
WRN [NNNN-indexer] warning: [tika] Tika disabled - service unreachable or invalid response (endpoint unreachable: http://localhost:9998/meta)
```

## Startup Autoconfig (`root.go`)

When `gocfl` runs with autoconfig enabled (`conf.Autoconfig` or `conf.Indexer.Optimize`), `runExtensionsAutoconfig` iterates `extension.GetRegisteredExtensions(log)` and calls `Autoconfig(log)` without extracting scripts or copying default `config.json` files.

> **Compatibility note (`indexer/v3`):** Both `runExtensionsAutoconfig` and `runExtensionsInitConfig` temporarily save `conf.Indexer.Optimize` and set it to `false` before calling `ext_NNNN_indexer.Init(conf.Indexer, false, log)`. This prevents older `indexer/v3` releases (e.g. `v3.0.52`) from running the deprecated `util.OptimizeConfig` prematurely inside `InitIndexer` and silently disabling Tika before `Autoconfig` probes it. This guard can be removed once `gocfl-cli` bumps to a newer `indexer/v3` release where `InitIndexer` no longer calls `OptimizeConfig`.

## Generated Directory Layout

With `--extensions --scripts`:

```text
<config-folder>/
├── gocfl.toml
├── scripts/
│   └── ...                        # extracted by InitializableConfig extensions
└── extensions/
    ├── storageroot/
    │   ├── initial/config.json
    │   ├── NNNN-gocfl-extension-manager/config.json
    │   └── <layout-and-digest-extensions>/config.json
    └── object/
        ├── initial/config.json
        ├── NNNN-gocfl-extension-manager/config.json
        ├── NNNN-metafile/
        │   ├── config.json
        │   └── gocfl-info-1.0.json
        └── <object-extensions>/config.json
```

For details on the optional interfaces see `gocfl` (`pkg/ocfl/extension/docs/INITCONFIG_AUTOCONFIG.md`). For a table of all 22 extension default templates see `gocfl-extensions` (`pkg/extension/DEFAULTS_AND_AUTOCONFIG.md`).
