---
layout: app

permalink: /Schreibzeug/
description: "Edit Word, Excel, PowerPoint and PDF files, together in real time"
license: "AGPL-3.0-only"

icons:
  - Schreibzeug/icons/256x256/.DirIcon
screenshots:
- https://raw.githubusercontent.com/Speicherstadt/schreibzeug/main/docs/screenshots/editor-light.png

authors:
  - name: "Speicherstadt"
    url: "https://github.com/Speicherstadt"

links:
  - type: GitHub
    url: Speicherstadt/schreibzeug
  - type: Download
    url: https://github.com/Speicherstadt/schreibzeug/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: Office files, edited together
    Exec: schreibzeug-desktop %F
    StartupWMClass: schreibzeug-desktop
    Icon: schreibzeug-desktop
    Name: Schreibzeug
    Terminal: false
    Type: Application
    MimeType: application/vnd.openxmlformats-officedocument.wordprocessingml.document
    X-AppImage-Name: Schreibzeug
    X-AppImage-Version: UNKNOWN
    X-AppImage-Arch: x86_64
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Speicherstadt|schreibzeug|latest|*x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: AGPL-3.0

appdata:
  Type: desktop-application
  ID: org.speicherstadt.schreibzeug
  Name:
    C: Schreibzeug
  Summary:
    C: Edit Word, Excel, PowerPoint and PDF files, together in real time
  Description:
    C: >-
      <p>Schreibzeug is the self-hosted, open-source alternative to Google Docs and Microsoft Office.
            The desktop app edits the Office files in your Documents folder with no server at all, opened
            by double-clicking a file, or works as a window onto a Schreibzeug server to edit them
            together in real time. Files stay .docx, .xlsx and .pptx.</p>
      <ul>
        <li>Documents with comments and track changes, tables of contents, spell check, templates and mail merge</li>
        <li>Spreadsheets with formulas, filters, charts, pivot tables and conditional formatting</li>
        <li>Presentations with layouts, themes, transitions, speaker notes and a slide show</li>
        <li>PDFs: fill in and sign forms, request signatures, redaction and text recognition for scans</li>
        <li>ZUGFeRD e-invoices, Markdown and plain text</li>
      </ul>
  
      <p>In German and English. Schreibzeug is in beta: make a backup before every update.</p>
  ProjectLicense: AGPL-3.0-only
  Categories:
  - Office
  - WordProcessor
  - Spreadsheet
  - Presentation
  Keywords:
    C:
    - office suite
    - Word documents
    - Excel spreadsheets
    - PowerPoint presentations
    - docx
    - xlsx
    - pptx
    - PDF
    - PDF editor
    - spreadsheet
    - presentation
    - collaborative editing
    - Google Docs alternative
    - Microsoft Office alternative
    - ONLYOFFICE alternative
    - ZUGFeRD
    - e-invoice
    - Markdown
  Url:
    homepage: https://schreibzeug.app/
    bugtracker: https://github.com/Speicherstadt/schreibzeug/issues
  Launchable:
    desktop-id:
    - Schreibzeug.desktop
  Provides:
    binaries:
    - schreibzeug-desktop
  Screenshots:
  - default: true
    caption:
      C: A Word document in the editor
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Speicherstadt/schreibzeug/main/docs/screenshots/editor-light.png
      lang: C
  - caption:
      C: A spreadsheet
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Speicherstadt/schreibzeug/main/docs/screenshots/spreadsheet-light.png
      lang: C
  - caption:
      C: A presentation
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Speicherstadt/schreibzeug/main/docs/screenshots/presentation-light.png
      lang: C
  - caption:
      C: Comments next to the document, with replies
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Speicherstadt/schreibzeug/main/docs/screenshots/comments-light.png
      lang: C
  - caption:
      C: 'A PDF: fill in a form, sign, redact'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Speicherstadt/schreibzeug/main/docs/screenshots/pdf-light.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
