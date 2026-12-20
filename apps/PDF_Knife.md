---
layout: app

permalink: /PDF_Knife/
description: "Merge, reorder & split PDF documents"

icons:
  - PDF_Knife/icons/256x256/sc-pdf-knife.png

screenshots:
  - PDF_Knife/screenshot.png

authors:
  - name: "sc-software-tools"
    url: "https://github.com/sc-software-tools"

links:
  - type: GitHub
    url: sc-software-tools/sc-utility-suite-dist
  - type: Download
    url: https://github.com/sc-software-tools/sc-utility-suite-dist/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: PDF Knife
    GenericName: PDF Editor
    Comment: Merge, reorder & split PDF documents
    Exec: sc-pdf-knife %F
    Icon: sc-pdf-knife
    Terminal: false
    Categories: Office
    StartupWMClass: PdfKnife.Desktop
    MimeType: application/pdf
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
    X-AppImage-Glibc-Required: GLIBC_2.33
---
