---
layout: app

permalink: /tpdf/
description: "View and edit PDF documents"
license: "MIT"

icons:
  - tpdf/icons/128x128/tpdf.png

screenshots:
  - tpdf/screenshot.png

authors:
  - name: "tstone-1"
    url: "https://github.com/tstone-1"

links:
  - type: GitHub
    url: tstone-1/tpdf
  - type: Download
    url: https://github.com/tstone-1/tpdf/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: Fast, lightweight PDF viewer and editor
    Exec: tpdf %F
    StartupWMClass: tpdf
    Icon: tpdf
    Name: tpdf
    Terminal: false
    Type: Application
    MimeType: application/pdf
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|tstone-1|tpdf|latest|tpdf_*_amd64.AppImage.zsync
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
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: com.timostein.tpdf
  Name:
    C: tpdf
  Summary:
    C: View and edit PDF documents
  Description:
    C: >-
      <p>Open PDF documents, annotate pages, fill in forms and save your changes.
          Text recognition adds a searchable text layer to scanned documents.</p>
  ProjectLicense: MIT
  Url:
    homepage: https://github.com/tstone-1/tpdf
  Launchable:
    desktop-id:
    - tpdf.desktop
  Provides:
    binaries:
    - tpdf
  ContentRating:
    oars-1.1: {}
---
