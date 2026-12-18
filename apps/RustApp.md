---
layout: app

permalink: /RustApp/
description: "RustApp — Ultra-fast, native-protocol WhatsApp desktop client built with Rust + Tauri"
license: "MIT"

icons:
  - RustApp/icons/128x128/whatrust.png

screenshots:
  - RustApp/screenshot.png

authors:
  - name: "Higgstor"
    url: "https://github.com/Higgstor"

links:
  - type: GitHub
    url: Higgstor/RustApp
  - type: Download
    url: https://github.com/Higgstor/RustApp/releases

desktop:
  Desktop Entry:
    Categories: 
    Comment: RustApp — Ultra-fast, native-protocol WhatsApp desktop client built with
      Rust + Tauri
    Exec: whatrust %U
    StartupWMClass: whatrust
    Icon: whatrust
    Name: RustApp
    Terminal: false
    Type: Application
    MimeType: x-scheme-handler/whatsapp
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
    X-AppImage-Payload-License: MIT
---
