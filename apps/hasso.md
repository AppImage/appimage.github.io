---
layout: app

permalink: /hasso/
description: "A free AI helper on your computer"
license: "LicenseRef-proprietary=https://hasso.studio/terms"

icons:
  - hasso/icons/128x128/hasso.png

screenshots:
  - hasso/screenshot.png

authors:

links:
  - type: Download
    url: https://hasso.studio/api/cloud/download/linux-x64?v=appimagehub

desktop:
  Desktop Entry:
    Categories: Office
    Comment: A helper on your computer
    Exec: hasso
    StartupWMClass: hasso
    Icon: hasso
    Name: hasso
    Terminal: false
    Type: Application
    MimeType: x-scheme-handler/hasso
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

appdata:
  Type: desktop-application
  ID: studio.hasso.app
  Name:
    C: hassō
  Summary:
    C: A free AI helper on your computer
  Description:
    C: >-
      <p>hassō is a helper on your computer for everybody, above all people who find computers hard. Answer three short
            questions (your name, its name, what you&apos;d like help with) and it helps: with the computer itself, letters
      and
            forms, questions, study, money at home, making things and a small business.</p>
      <p>It is free to use, with no account, key or card. It thinks with free online models, or with a model on this
            computer where one fits. It asks before it changes anything, and almost everything it changes can be undone.
            Paid add-ons are optional and always show their price first.</p>
      <p>The Linux version is a beta.</p>
  ProjectLicense: LicenseRef-proprietary=https://hasso.studio/terms
  Categories:
  - Utility
  Keywords:
    C:
    - AI
    - assistant
    - helper
    - chat
  Url:
    homepage: https://hasso.studio
    bugtracker: https://github.com/hassocrew/hasso/issues
    help: https://hasso.studio/help
  Icon:
    stock: hasso
  Launchable:
    desktop-id:
    - hasso.desktop
  Provides:
    binaries:
    - hasso
  Releases:
  - version: 0.12.48
    unix-timestamp: 1796947200
  ContentRating:
    oars-1.1: {}
---
