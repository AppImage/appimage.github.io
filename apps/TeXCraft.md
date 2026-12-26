---
layout: app

permalink: /TeXCraft/
description: "Write LaTeX and see the PDF as you type"
license: "MIT OR Apache-2.0"

icons:
  - TeXCraft/icons/scalable/io.gitlab.severin_lemaignan.TeXCraft.svg
screenshots:
- https://gitlab.com/severin-lemaignan/texcraft/-/raw/main/docs/images/editor-magazine.jpg

authors:
  - name: "skadge"
    url: "https://github.com/skadge"

links:
  - type: GitHub
    url: skadge/texcraft
  - type: Download
    url: https://github.com/skadge/texcraft/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: TeXCraft
    GenericName: LaTeX Editor
    Comment: Write LaTeX and see the PDF as you type
    Exec: texcraft %f
    Icon: io.gitlab.severin_lemaignan.TeXCraft
    Terminal: false
    Categories: Office
    MimeType: text/x-tex
    Keywords: LaTeX
    StartupWMClass: io.gitlab.severin_lemaignan.TeXCraft
    X-AppImage-Version: 0.40.2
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
---
