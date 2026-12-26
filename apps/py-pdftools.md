---
layout: app

permalink: /py-pdftools/
description: "Edit PDF documents: annotate, redact, label, stamp, arrange and impose their pages"
license: "GPL-3.0"

icons:
  - py-pdftools/icons/scalable/py-pdftools.svg

screenshots:
  - py-pdftools/screenshot.png

authors:
  - name: "nivaca"
    url: "https://github.com/nivaca"

links:
  - type: GitHub
    url: nivaca/py-pdftools
  - type: Download
    url: https://github.com/nivaca/py-pdftools/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: py-pdftools
    GenericName: PDF editor
    GenericName[es]: Editor de PDF
    Comment: 'Edit PDF documents: annotate, redact, label, stamp, arrange and impose
      their pages'
    Comment[es]: 'Editar documentos PDF: anotar, censurar, etiquetar, sellar, ordenar
      e imponer sus páginas'
    Keywords: annotate
    Keywords[es]: anotar
    Categories: Office
    Icon: py-pdftools
    Exec: py-pdftools-gui %F
    MimeType: application/pdf
    Terminal: false
    StartupNotify: true
    StartupWMClass: py-pdftools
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: GPL-3.0
---
