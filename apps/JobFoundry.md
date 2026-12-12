---
layout: app

permalink: /JobFoundry/
description: "Job search pipeline with fit scoring, resume tailoring and PDF export"
license: "AGPL-3.0-only"

icons:
  - JobFoundry/icons/128x128/jobfoundry.png
screenshots:
- https://jobfoundry.covai.org/images/assets/screenshots/extension%20popup.png

authors:
  - name: "Covai-Labs"
    url: "https://github.com/Covai-Labs"

links:
  - type: GitHub
    url: Covai-Labs/JobFoundry
  - type: Download
    url: https://github.com/Covai-Labs/JobFoundry/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: JobFoundry
    GenericName: Job Search Dashboard
    Comment: Job search pipeline with fit scoring, resume tailoring and PDF export
    Exec: jobfoundry
    Icon: jobfoundry
    Categories: Office
    Terminal: true
    StartupNotify: false
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Covai-Labs|JobFoundry|latest|JobFoundry-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.39
    X-AppImage-Payload-License: AGPL-3.0
---
