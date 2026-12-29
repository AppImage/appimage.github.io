---
layout: app

permalink: /OpenSSH_GUI/
description: "A graphical user interface for OpenSSH key management"
license: "MIT"

icons:
  - OpenSSH_GUI/icons/scalable/openssh-gui.svg
screenshots:
- https://raw.githubusercontent.com/frequency403/OpenSSH-GUI/master/images/MainView.png

authors:
  - name: "frequency403"
    url: "https://github.com/frequency403"

links:
  - type: GitHub
    url: frequency403/OpenSSH-GUI
  - type: Download
    url: https://github.com/frequency403/OpenSSH-GUI/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: OpenSSH GUI
    Comment: A graphical user interface for OpenSSH key management
    Icon: openssh-gui
    Exec: openssh-gui
    Categories: System
    X-AppImage-Version: 3.4.0
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|frequency403|OpenSSH-GUI|latest|OpenSSH-GUI-x86_64.AppImage.zsync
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
