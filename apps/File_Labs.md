---
layout: app

permalink: /File_Labs/
description: "Two-pane file manager whose copies ask about conflicts once"
license: "MIT"

icons:
  - File_Labs/icons/256x256/filelabs.png

screenshots:
  - File_Labs/screenshot.png

authors:
  - name: "limburatorul"
    url: "https://github.com/limburatorul"

links:
  - type: GitHub
    url: limburatorul/file-labs
  - type: Download
    url: https://github.com/limburatorul/file-labs/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: File Labs
    GenericName: File Manager
    Comment: Two-pane file manager whose copies ask about conflicts once
    Exec: filelabs %U
    Icon: filelabs
    Terminal: false
    Categories: System
    MimeType: inode/directory
    Keywords: files
    StartupWMClass: filelabs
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
    X-AppImage-Glibc-Required: GLIBC_2.27
    X-AppImage-Payload-License: MIT
---
