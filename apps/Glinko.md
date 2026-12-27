---
layout: app

permalink: /Glinko/
description: "Glinko by Altumptic — agentless SOC platform over SSH: SIEM, EDR, FIM, NDR, MITRE ATT&CK, SOAR, GRC, Wazuh/Datadog integrations, optional agents, proxy/Tor routing with kill switch and encrypted secrets. Web app or portable desktop app for Windows and Linux."
license: "MIT"

icons:
  - Glinko/icons/1024x1024/lemonsees.png

screenshots:
  - Glinko/screenshot.png

authors:
  - name: "Altumptic"
    url: "https://github.com/Altumptic"

links:
  - type: GitHub
    url: Altumptic/Glinko
  - type: Download
    url: https://github.com/Altumptic/Glinko/releases

desktop:
  Desktop Entry:
    Name: LemonSees
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: lemonsees
    StartupWMClass: LemonSees
    X-AppImage-Version: 3.10.1
    Comment: 'Glinko by Altumptic — agentless SOC platform over SSH: SIEM, EDR, FIM,
      NDR, MITRE ATT&CK, SOAR, GRC, Wazuh/Datadog integrations, optional agents, proxy/Tor
      routing with kill switch and encrypted secrets. Web app or portable desktop app
      for Windows and Linux.'
    Categories: Network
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT
---
