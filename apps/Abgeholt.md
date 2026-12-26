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
            browser with your own session, and hands them on via file webhook, for example to the document archive Belegt,
            the bookkeeping app Haben or Lexware Office. A GetMyInvoices alternative: open source, on your own computer,
            no subscription, and your credentials stay with you.</p>
      <ul>
        <li>Recipes for many portals included, such as Amazon, eBay, Google, GitHub, Tesla, Booking.com and Airbnb</li>
        <li>Sign in on the portal&apos;s real page, with 2FA, captcha or passkey; Abgeholt keeps the session, not your password</li>
        <li>Several accounts per portal, one click fetches everything new, or daily on its own</li>
        <li>A list of all invoices with preview of the PDF and the e-invoice XML</li>
        <li>Forwarding by webhook with templates for Belegt, Haben and Lexware Office, with retries</li>
        <li>A portal is missing? Your AI agent builds the recipe with you from the app (MCP server included)</li>
      </ul>
  
      <p>The interface opens in its own window or a browser tab, in German and English.</p>
  ProjectLicense: AGPL-3.0-only
  Categories:
  - Office
  - Finance
  Keywords:
    C:
    - invoices
    - receipts
    - bookkeeping
    - portal
    - accounting
    - Amazon
    - eBay
    - Cloudflare
    - GitHub
    - Google
    - webhook
    - GetMyInvoices alternative
    - Rechnungen
    - Belege
    - Buchhaltung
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
  - caption:
      C: Forwarding to Belegt, Haben or other apps, with the state of every delivery
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Speicherstadt/abgeholt/main/docs/assets/screenshots/weitergabe-hell.png
      lang: C
  - caption:
      C: The recipe catalog with search and filter
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Speicherstadt/abgeholt/main/docs/assets/screenshots/rezepte-hell.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
