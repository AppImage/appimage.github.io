---
layout: app

permalink: /Kosh/
description: "Native GPU-accelerated multi-database IDE"
license: "Apache-2.0Apache-2.0"

icons:
  - Kosh/icons/scalable/cd.cc.kosh.Kosh.svg
screenshots:
- https://kosh.cc.cd/screenshots/kosh-workspace.png

authors:
  - name: "koshdb"
    url: "https://github.com/koshdb"

links:
  - type: GitHub
    url: koshdb/kosh
  - type: Download
    url: https://github.com/koshdb/kosh/releases

desktop:
  Desktop Entry:
    Name: Kosh
    GenericName: Database IDE
    Comment: High-performance native multi-database client built with Rust and GPUI
    Exec: kosh %U
    Icon: cd.cc.kosh.Kosh
    Terminal: false
    Type: Application
    Categories: Development
    Keywords: sql
    MimeType: application/sql
    StartupNotify: true
    StartupWMClass: cd.cc.kosh.Kosh
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: Apache-2.0

appdata:
  Type: desktop-application
  ID: cd.cc.kosh.Kosh
  Name:
    C: Kosh
  Summary:
    C: Native GPU-accelerated multi-database IDE
  Description:
    C: >-
      <p>Kosh is a fast, native, memory-efficient multi-database client built with Rust and GPUI.
            It supports PostgreSQL, MySQL, MariaDB, SQLite, libSQL/Turso, DuckDB, MongoDB, Redis, Valkey,
            ClickHouse, and SQL Server, plus Pure-Rust Rhai extensions and out-of-process driver plugins.</p>
      <p>Features include multi-cell inline grid editing, staged transactional SQL diffs, schema-aware
            autocomplete, server WHERE filtering, transposed record views, encrypted local credential vaulting
            with SHA-256-CTR + HMAC-SHA256, and full keyboard navigation.</p>
  ProjectLicense: Apache-2.0
  Categories:
  - Development
  - Database
  Keywords:
    C:
    - sql
    - database
    - postgresql
    - mysql
    - sqlite
    - mongodb
    - redis
    - duckdb
    - clickhouse
  Url:
    homepage: https://kosh.cc.cd
    bugtracker: https://github.com/koshdb/kosh/issues
    help: https://kosh.cc.cd/docs
  Launchable:
    desktop-id:
    - cd.cc.kosh.Kosh.desktop
  Provides:
    binaries:
    - kosh
  Screenshots:
  - default: true
    caption:
      C: Multi-database workspace with virtualized schema explorer, SQL console, and foreign-key data grid
    thumbnails: []
    source-image:
      url: https://kosh.cc.cd/screenshots/kosh-workspace.png
      width: 1440
      height: 900
      lang: C
  - caption:
      C: Table browser with typed columns, server WHERE filter bar, and relation navigation
    thumbnails: []
    source-image:
      url: https://kosh.cc.cd/screenshots/kosh-table-where.png
      width: 1440
      height: 900
      lang: C
  - caption:
      C: Hierarchical UI and Theme Studio with customizable keymaps, presets, and DataGrid type styles
    thumbnails: []
    source-image:
      url: https://kosh.cc.cd/screenshots/kosh-studio.png
      width: 1440
      height: 900
      lang: C
  Releases:
  - version: 0.6.2
    unix-timestamp: 1797897600
    description:
      C: >-
        <p>MySQL and MariaDB share one session per server by default. New logins pause when the server is full. Restored layouts
        keep their keyboard shortcuts.</p>
  - version: 0.6.1
    unix-timestamp: 1797897600
    description:
      C: >-
        <p>Manage shared sessions, install database drivers and browse the marketplace. Linux gains an X11 software renderer.</p>
  - version: 0.5.7
    unix-timestamp: 1797465600
    description:
      C: >-
        <p>Restore tabs offline, reuse sessions across schema refreshes and release idle MySQL and MariaDB browsing connections.
        Cached results now share memory until edited.</p>
  - version: 0.5.4
    unix-timestamp: 1797379200
    description:
      C: >-
        <ul>
          <li>Compiled Linux AppImage, Debian, and RPM releases on Ubuntu 22.04 LTS baseline (glibc 2.35+) for broad Linux distribution
        compatibility.</li>
          <li>Completed AppStream 1.0 metadata, Flathub offline Rust packaging, Windows MSIX bundle, Chocolatey .nupkg, multi-file
        Winget manifest, Scoop bucket, and Homebrew Tap automation.</li>
        </ul>
  - version: 0.5.3
    unix-timestamp: 1797379200
    description:
      C: >-
        <ul>
          <li>Fixed virtualized Data Grid flex layout collapse and offset/limit paging parameters across normal, transposed,
        and JSON/Text viewers.</li>
          <li>Saved connection and database targets in Query History with 1-click re-run, stabilized single-tab smart headers,
        and improved MySQL/MongoDB resilience.</li>
        </ul>
  - version: 0.5.2
    unix-timestamp: 1797379200
  - version: 0.5.1
    unix-timestamp: 1797292800
  - version: 0.4.1
    unix-timestamp: 1797292800
  - version: 0.3.1
    unix-timestamp: 1796947200
  - version: 0.2.1
    unix-timestamp: 1796947200
  ContentRating:
    oars-1.1: {}
---
