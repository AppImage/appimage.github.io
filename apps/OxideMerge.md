---
layout: app

permalink: /OxideMerge/
description: "Compare and merge folders, text, binary files, images and web pages"
license: "MIT"

icons:
  - OxideMerge/icons/256x256/oxidemerge.png
screenshots:
- https://raw.githubusercontent.com/kuopinghsu/OxideMerge/v0.9.11/docs/images/en/folder.png

authors:
  - name: "kuopinghsu"
    url: "https://github.com/kuopinghsu"

links:
  - type: GitHub
    url: kuopinghsu/OxideMerge
  - type: Download
    url: https://github.com/kuopinghsu/OxideMerge/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: OxideMerge
    GenericName: Diff and Merge Tool
    Comment: Compare and merge folders, text files, binary files, images and web pages
    Exec: oxidemerge %F
    Icon: oxidemerge
    Terminal: false
    StartupWMClass: oxidemerge
    Categories: Development
    Keywords: diff
    MimeType: inode/directory
    X-AppImage-Version: 0.9.11
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|kuopinghsu|OxideMerge|latest|oxidemerge-*-linux-x64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.kuopinghsu.OxideMerge
  Name:
    C: OxideMerge
  Summary:
    C: Compare and merge folders, text, binary files, images and web pages
  Description:
    C: >-
      <p>OxideMerge is a diff and merge tool. It compares two or three folders, text files, binary
            files, images and web pages side by side, and merges the differences.</p>
      <ul>
        <li>Two-way and three-way comparison of files and folders, with filters and rules</li>
        <li>Resolve Git merge conflicts in a three-way view</li>
        <li>Compare local folders with SFTP, FTP or web addresses</li>
        <li>Binary, image, CSV and web page comparison</li>
        <li>Release summaries that compare two folders or saved reviews</li>
      </ul>
  ProjectLicense: MIT
  Categories:
  - Development
  - RevisionControl
  Keywords:
    C:
    - diff
    - merge
    - compare
    - folder
    - conflict
  Url:
    homepage: https://github.com/kuopinghsu/OxideMerge
    bugtracker: https://github.com/kuopinghsu/OxideMerge/issues
  Launchable:
    desktop-id:
    - oxidemerge.desktop
  Provides:
    binaries:
    - oxidemerge
  Screenshots:
  - default: true
    caption:
      C: Folder comparison
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/kuopinghsu/OxideMerge/v0.9.11/docs/images/en/folder.png
      lang: C
  - caption:
      C: Text comparison with inline differences
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/kuopinghsu/OxideMerge/v0.9.11/docs/images/en/inline.png
      lang: C
  - caption:
      C: Resolving a merge conflict in a three-way view
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/kuopinghsu/OxideMerge/v0.9.11/docs/images/en/conflict.png
      lang: C
  Releases:
  - version: 0.9.11
    unix-timestamp: 1796774400
  ContentRating:
    oars-1.1: {}
---
