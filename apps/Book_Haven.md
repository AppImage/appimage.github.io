---
layout: app

permalink: /Book_Haven/
description: "A local book catalog desktop application."

icons:
  - Book_Haven/icons/128x128/book-haven.png

screenshots:
  - Book_Haven/screenshot.png

authors:
  - name: "sam-ben77"
    url: "https://github.com/sam-ben77"

links:
  - type: GitHub
    url: sam-ben77/book-haven
  - type: Download
    url: https://github.com/sam-ben77/book-haven/releases

desktop:
  Desktop Entry:
    Name: Book Haven
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: book-haven
    StartupWMClass: Book Haven
    X-AppImage-Version: 0.0.2
    Comment: A local book catalog desktop application.
    Categories: Education
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.38

electron: {"name":"book-haven","productName":"Book Haven","version":"0.0.2","description":"A local book catalog desktop application.","private":true,"type":"module","main":"out/main/index.js","author":"Book Haven contributors","license":"UNLICENSED","engines":{"node":">=22.12.0"},"dependencies":{"@base-ui/react":"^1.10.0","@duckdb/node-api":"1.4.4-r.1","better-sqlite3":"^13.2.0","class-variance-authority":"^0.7.1","clsx":"^2.1.1","csv-parse":"^7.0.3","lucide-react":"^1.94.0","react":"^19.3.1","react-dom":"^19.3.1","tailwind-merge":"^3.7.3","tar":"8.1.12","yauzl":"^3.4.0"},"overrides":{"minimatch@^9.0.3":"^11.0.19","minimatch@^10.2.5":"^11.0.19","semver@~7.7.3":"^7.8.6","plist@3.1.0":"^5.2.2","tar@7":"^8.1.12","node-gyp@^12.2.0":"^13.2.0"},"homepage":"https://github.com/sam-ben77/book-haven"}
---
