---
layout: app

permalink: /Abgeholt/
description: "Fetch invoices from online portals and forward them"
license: "AGPL-3.0-only"

icons:
  - Abgeholt/icons/scalable/abgeholt.svg
screenshots:
- https://raw.githubusercontent.com/Speicherstadt/abgeholt/main/docs/assets/screenshots/rechnungen-hell.png

authors:
  - name: "Speicherstadt"
    url: "https://github.com/Speicherstadt"

links:
  - type: GitHub
    url: Speicherstadt/abgeholt
  - type: Download
    url: https://github.com/Speicherstadt/abgeholt/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Abgeholt
    GenericName: Invoice fetcher
    GenericName[de]: Rechnungen abholen
    Comment: Fetch invoices from online portals and forward them
    Comment[de]: Rechnungen aus Online-Portalen holen und weitergeben
    Exec: abgeholt
    Icon: abgeholt
    Terminal: false
    Categories: Office
    Keywords: invoices
    StartupWMClass: Abgeholt
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Speicherstadt|abgeholt|latest|abgeholt-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: AGPL-3.0

appdata:
  Type: desktop-application
  ID: org.speicherstadt.abgeholt
  Name:
    C: Abgeholt
  Summary:
    C: Fetch invoices from online portals and forward them
  Description:
    C: >-
      <p>Abgeholt fetches your invoices from online portals, from Amazon to your mobile provider, via API or in the
            browser with your own session, and hands them on via file webhook, for example to the document archive Belegt
            or the bookkeeping app Haben.</p>
      <p>Open source, on your own computer, no subscription, and your credentials stay with you. The interface opens in
            its own window or a browser tab.</p>
  DeveloperName:
    C: Tristan Teufel
  ProjectLicense: AGPL-3.0-only
  Categories:
  - Office
  - Finance
  Url:
    homepage: https://speicherstadt.org/abgeholt/
    bugtracker: https://github.com/Speicherstadt/abgeholt/issues
  Launchable:
    desktop-id:
    - org.speicherstadt.abgeholt.desktop
  Provides:
    binaries:
    - abgeholt
  Screenshots:
  - default: true
    caption:
      C: Invoices from several portals with search, filters and forwarding status
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Speicherstadt/abgeholt/main/docs/assets/screenshots/rechnungen-hell.png
      lang: C
  - caption:
      C: Accounts, one per portal
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Speicherstadt/abgeholt/main/docs/assets/screenshots/konten-hell.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
