---
layout: app

permalink: /QBNex/
description: "QBasic compiler that builds standalone executables"
license: "GPL-3.0-or-later"

icons:
  - QBNex/icons/512x512/qbnex.png
screenshots:
- https://raw.githubusercontent.com/thirawat27/QBNex/v2.1.2/assets/showcase/qbnex-at-work.png

authors:
  - name: "thirawat27"
    url: "https://github.com/thirawat27"

links:
  - type: GitHub
    url: thirawat27/QBNex
  - type: Download
    url: https://github.com/thirawat27/QBNex/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: QBNex
    GenericName: BASIC Compiler
    Comment: Compile QBasic and QuickBASIC programs into standalone executables
    Exec: qb %f
    Icon: qbnex
    Terminal: true
    Categories: Development
    Keywords: QBasic
    MimeType: text/x-basic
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
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.thirawat27.QBNex
  Name:
    C: QBNex
  Summary:
    C: QBasic compiler that builds standalone executables
  Description:
    C: >-
      <p>QBNex is a modern QBasic compiler built to keep the QuickBASIC and QBasic spirit alive.
            Classic BASIC programs compile as they are, and a standard library, editor tools and
            a browser build come with it.</p>
      <p>QBNex is a command line tool: run qb with a .bas file to build a standalone
            executable, or qb --help to see what it can do.</p>
  ProjectLicense: GPL-3.0-or-later
  Categories:
  - Development
  Url:
    homepage: https://github.com/thirawat27/QBNex
    bugtracker: https://github.com/thirawat27/QBNex/issues
  Launchable:
    desktop-id:
    - io.github.thirawat27.QBNex.desktop
  Provides:
    binaries:
    - qb
  Screenshots:
  - default: true
    caption:
      C: Write a QBasic program, compile it with qb and run the result
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/thirawat27/QBNex/v2.1.2/assets/showcase/qbnex-at-work.png
      lang: C
  - caption:
      C: A ray tracer in about 100 lines of BASIC, compiled with QBNex
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/thirawat27/QBNex/v2.1.2/assets/showcase/raytrace.png
      lang: C
  - caption:
      C: A QuickBASIC-style text-mode application
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/thirawat27/QBNex/v2.1.2/assets/showcase/textui.png
      lang: C
  - caption:
      C: Star Patrol, an arcade game written in BASIC
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/thirawat27/QBNex/v2.1.2/assets/showcase/starfighter.png
      lang: C
  Releases:
  - version: 2.1.2
    unix-timestamp: 1796428800
  ContentRating:
    oars-1.1: {}
---
