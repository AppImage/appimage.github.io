---
layout: app

permalink: /GoGoSql/
description: "Multi-dialect SQL IDE"
license: "GPL-3.0-or-later"

icons:
  - GoGoSql/icons/128x128/gogosql.png
screenshots:
- https://raw.githubusercontent.com/meserico/gogosql/main/docs/screenshots/01-main-window.png

authors:
  - name: "meserico"
    url: "https://github.com/meserico"

links:
  - type: GitHub
    url: meserico/gogosql
  - type: Download
    url: https://github.com/meserico/gogosql/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: GoGoSql
    GenericName: SQL Client
    Comment: Database client for SQLite, PostgreSQL, SQL Server, MySQL, Oracle, DuckDB
      and ODBC
    Exec: gogosql
    Icon: gogosql
    Terminal: false
    Categories: Development
    StartupWMClass: com.meserico.gogosql
    X-AppImage-Version: 0.9.2
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|meserico|gogosql|latest|GoGoSql-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: com.meserico.gogosql
  Name:
    C: GoGoSql
  Summary:
    fr: EDI SQL multi-dialecte
    C: Multi-dialect SQL IDE
    it: IDE SQL multi-dialetto
    es: IDE SQL multidialecto
    de: Multi-Dialekt-SQL-IDE
  Description:
    C: >-
      <p>GoGoSql is a SQL workbench for several database engines at once: PostgreSQL, MySQL and
            MariaDB, SQL Server, Oracle, SQLite, DuckDB, and anything reachable through ODBC.</p>
      <p>Its window holds everything the work needs, side by side:</p>
  
      <ul>
        <li>An editor with highlighting and completion, and the results underneath</li>
        <li>A catalogue of the connected databases, with the design of a table or a view</li>
        <li>Editors for views and stored routines, saved straight back to the database</li>
        <li>Import and export in several formats, with a history that repeats them</li>
        <li>A visual query builder for the queries nobody wants to type</li>
      </ul>
  
      <p>The interface speaks English, Italian, Spanish, French and German.</p>
  ProjectLicense: GPL-3.0-or-later
  Categories:
  - Development
  - Database
  Url:
    homepage: https://github.com/meserico/gogosql
    bugtracker: https://github.com/meserico/gogosql/issues
  Launchable:
    desktop-id:
    - com.meserico.gogosql.desktop
  Screenshots:
  - default: true
    caption:
      C: The main window
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/meserico/gogosql/main/docs/screenshots/01-main-window.png
      lang: C
  - caption:
      C: The SQL editor and its results
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/meserico/gogosql/main/docs/screenshots/02-sql-editor.png
      lang: C
  Releases:
  - version: 0.9.2
    unix-timestamp: 1796860800
  - version: 0.9.1
    unix-timestamp: 1796860800
  - version: 0.9.0
    unix-timestamp: 1796774400
  - version: 0.8.0
    unix-timestamp: 1796774400
  - version: 0.7.0
    unix-timestamp: 1796774400
  - version: 0.6.0
    unix-timestamp: 1796774400
  - version: 0.5.0
    unix-timestamp: 1796601600
  - version: 0.1.13
    unix-timestamp: 1789948800
    description:
      C: >-
        <p>The first release packaged for Linux.</p>
  ContentRating:
    oars-1.1: {}
---
