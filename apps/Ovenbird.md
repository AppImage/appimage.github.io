---
layout: app

permalink: /Ovenbird/
description: "LaTeX editor and local bibliography manager"
license: "GPL-3.0-or-later"

icons:
  - Ovenbird/icons/scalable/io.github.diegopn.ovenbird.svg
screenshots:
- https://raw.githubusercontent.com/diegopn/ovenbird/c5c5b4ebbabc95574c4e4d03d57942aa7ed250a3/data/screenshots/ovenbird-editor-compiled.png

authors:
  - name: "diegopn"
    url: "https://github.com/diegopn"

links:
  - type: GitHub
    url: diegopn/ovenbird
  - type: Download
    url: https://github.com/diegopn/ovenbird/releases

desktop:
  Desktop Entry:
    Name: Ovenbird
    Comment: LaTeX editor and local bibliography manager
    Comment[pt_BR]: Editor LaTeX e gerenciador local de referências
    Comment[es]: Editor de LaTeX y gestor de bibliografía local
    Exec: ovenbird %f
    Icon: io.github.diegopn.ovenbird
    Terminal: false
    Type: Application
    Categories: Office
    MimeType: text/x-tex
    StartupNotify: true
    Keywords: LaTeX
    Keywords[pt_BR]: LaTeX
    Keywords[es]: LaTeX
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-3.0
---
