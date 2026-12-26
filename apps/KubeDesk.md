---
layout: app

permalink: /KubeDesk/
description: "Connect to and control remote devices"
license: "Apache-2.0"

icons:
  - KubeDesk/icons/128x128/com.usekube.kubedesk.png

screenshots:
  - KubeDesk/screenshot.png

authors:
  - name: "suka233"
    url: "https://github.com/suka233"

links:
  - type: GitHub
    url: suka233/kubedesk
  - type: Download
    url: https://github.com/suka233/kubedesk/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: KubeDesk
    Comment: Connect to and control remote devices
    Exec: kubedesk-desktop %u
    Icon: com.usekube.kubedesk
    StartupWMClass: com.usekube.kubedesk
    Terminal: false
    Categories: Network
    MimeType: x-scheme-handler/kubedesk
    X-AppImage-Version: 0.3.3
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
