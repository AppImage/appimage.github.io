---
layout: app

permalink: /spring2/
description: "FASTQ/FASTA compression and decompression tool"
license: "LicenseRef-Proprietary"

icons:
  - spring2/icons/512x512/spring2.png

screenshots:
  - spring2/screenshot.png

authors:
  - name: "thisisamirv"
    url: "https://github.com/thisisamirv"

links:
  - type: GitHub
    url: thisisamirv/SPRING2
  - type: Download
    url: https://github.com/thisisamirv/SPRING2/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: SPRING2
    Exec: spring2
    Icon: spring2
    Categories: Science
    Terminal: true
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
    X-AppImage-Glibc-Required: GLIBC_2.17

appdata:
  Type: desktop-application
  ID: io.github.thisisamirv.spring2.desktop
  Name:
    C: SPRING2
  Summary:
    C: FASTQ/FASTA compression and decompression tool
  Description:
    C: >-
      <p>SPRING2 is a cross-platform genomic read compressor for FASTQ/FASTA workflows.</p>
  ProjectLicense: LicenseRef-Proprietary
  Launchable:
    desktop-id:
    - io.github.thisisamirv.spring2.desktop
---
