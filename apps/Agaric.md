---
layout: app

permalink: /Agaric/
description: "Notes, a daily journal and tasks, kept on your own devices"
license: "GPL-3.0-or-later"

icons:
  - Agaric/icons/128x128/agaric.png
screenshots:
- https://raw.githubusercontent.com/jfolcini/agaric/1.2.0/packaging/appimagehub/screenshots/journal.png

authors:
  - name: "jfolcini"
    url: "https://github.com/jfolcini"

links:
  - type: GitHub
    url: jfolcini/agaric
  - type: Download
    url: https://github.com/jfolcini/agaric/releases

desktop:
  Desktop Entry:
    Categories: Office
    Exec: agaric %U
    StartupWMClass: agaric
    Icon: agaric
    Name: Agaric
    Terminal: false
    Type: Application
    MimeType: x-scheme-handler/agaric
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|jfolcini|agaric|latest|Agaric_*_amd64.AppImage.zsync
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
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.jfolcini.Agaric
  Name:
    C: Agaric
  Summary:
    C: Notes, a daily journal and tasks, kept on your own devices
  Description:
    C: >-
      <p>Agaric is a note-taking app for one person and their own devices.
            Write in today&apos;s page, turn a line into a task, link it to another
            page, and find it again later. Everything is kept in a database on
            your computer. There is no account, no server and no cloud copy.</p>
      <p>It is for someone who thinks in outlines, keeps a daily journal,
            tracks tasks beside their notes, and wants a phone and a computer to
            hold the same notes without a subscription.</p>
      <p>What you can do:</p>
  
      <ul>
        <li>Journal: a page for each day, shown as a day, a week, a month or one continuous stream.</li>
        <li>Outline: every paragraph, heading or task is a block that nests, folds and drags.</li>
        <li>Tasks: states, priorities, due dates and repeats, and an Agenda that gathers the tasks of every page.</li>
        <li>Links and tags: they survive a rename, every page lists what links to it, and a graph shows how pages connect.</li>
        <li>Search: find words in every note, and narrow the results by tag, task state or date.</li>
        <li>Sync: pair your devices once, and they sync directly over your own network while Agaric is open on both.</li>
        <li>Yours to keep: Markdown import and export, no telemetry and no ads.</li>
      </ul>
  
      <p>What it does not do: there is no cloud copy, no iPhone app and no
            sharing with other people. Agaric also runs on Android, Windows and
            macOS.</p>
  ProjectLicense: GPL-3.0-or-later
  Categories:
  - Office
  - WordProcessor
  - Utility
  Keywords:
    C:
    - outliner
    - notes
    - tasks
    - journal
    - knowledge-base
    - local-first
    - markdown
  Url:
    homepage: https://github.com/jfolcini/agaric
    bugtracker: https://github.com/jfolcini/agaric/issues
  Launchable:
    desktop-id:
    - Agaric.desktop
  Screenshots:
  - default: true
    caption:
      C: Today's page, with the tasks of every other page beside it
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/jfolcini/agaric/1.2.0/packaging/appimagehub/screenshots/journal.png
      lang: C
  - caption:
      C: 'A page: headings, nested blocks, tasks with dates, a tip and a table'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/jfolcini/agaric/1.2.0/packaging/appimagehub/screenshots/page.png
      lang: C
  - caption:
      C: The Agenda gathers the open tasks of every page, day by day
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/jfolcini/agaric/1.2.0/packaging/appimagehub/screenshots/agenda.png
      lang: C
  - caption:
      C: The week in seven columns, each day with its first words and its tasks
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/jfolcini/agaric/1.2.0/packaging/appimagehub/screenshots/week.png
      lang: C
  Releases:
  - version: 1.2.0
    unix-timestamp: 1798761600
  - version: 1.1.2
    unix-timestamp: 1798502400
  - version: 1.1.1
    unix-timestamp: 1798416000
  - version: 1.1.0
    unix-timestamp: 1798243200
  - version: 1.0.12
    unix-timestamp: 1797811200
  - version: 1.0.11
    unix-timestamp: 1797811200
  - version: 1.0.10
    unix-timestamp: 1797292800
  - version: 1.0.9
    unix-timestamp: 1797033600
  - version: 1.0.8
    unix-timestamp: 1796860800
  - version: 1.0.7
    unix-timestamp: 1796860800
  - version: 1.0.6
    unix-timestamp: 1796860800
  - version: 1.0.5
    unix-timestamp: 1796774400
  - version: 1.0.4
    unix-timestamp: 1796601600
  - version: 1.0.3
    unix-timestamp: 1796342400
  - version: 1.0.2
    unix-timestamp: 1796342400
  - version: 1.0.1
    unix-timestamp: 1796169600
  - version: 1.0.0
    unix-timestamp: 1795996800
  - version: 0.27.0
    unix-timestamp: 1795737600
  - version: 0.26.0
    unix-timestamp: 1795046400
  - version: 0.25.0
    unix-timestamp: 1794873600
  - version: 0.24.0
    unix-timestamp: 1794614400
  - version: 0.23.0
    unix-timestamp: 1793923200
  ContentRating:
    oars-1.1: {}
---
