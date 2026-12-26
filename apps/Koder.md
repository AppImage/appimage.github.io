---
layout: app

permalink: /Koder/

icons:
  - Koder/icons/128x128/koder.png

screenshots:
  - Koder/screenshot.png

authors:
  - name: "aixplain"
    url: "https://github.com/aixplain"

links:
  - type: GitHub
    url: aixplain/koder
  - type: Download
    url: https://github.com/aixplain/koder/releases

desktop:
  Desktop Entry:
    Name: aixplain
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: koder
    StartupWMClass: aixplain
    X-AppImage-Version: 0.6.5
    MimeType: x-scheme-handler/koder
    Categories: Development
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
    X-AppImage-Glibc-Required: GLIBC_2.34

electron: {"name":"koder","private":true,"version":"0.6.5","type":"module","license":"UNLICENSED","homepage":"https://aixplain.com","author":{"name":"aixplain","email":"hello@aixplain.com"},"main":"./out/main/bootstrap.js","dependencies":{"@napi-rs/keyring":"2.1.2","@parcel/watcher":"2.5.1","drizzle-orm":"catalog:","effect":"catalog:","electron-context-menu":"4.1.2","electron-log":"^5","electron-store":"^10","electron-updater":"^6","electron-window-state":"^5.0.3","marked":"^15"},"optionalDependencies":{"@lydell/node-pty-darwin-arm64":"1.2.0-beta.10","@lydell/node-pty-darwin-x64":"1.2.0-beta.10","@lydell/node-pty-linux-arm64":"1.2.0-beta.10","@lydell/node-pty-linux-x64":"1.2.0-beta.10","@lydell/node-pty-win32-arm64":"1.2.0-beta.10","@lydell/node-pty-win32-x64":"1.2.0-beta.10","@napi-rs/keyring-darwin-arm64":"2.1.2","@napi-rs/keyring-darwin-x64":"2.1.2","@parcel/watcher-darwin-arm64":"2.5.1","@parcel/watcher-darwin-x64":"2.5.1","@parcel/watcher-linux-arm64-glibc":"2.5.1","@parcel/watcher-linux-arm64-musl":"2.5.1","@parcel/watcher-linux-x64-glibc":"2.5.1","@parcel/watcher-linux-x64-musl":"2.5.1","@parcel/watcher-win32-arm64":"2.5.1","@parcel/watcher-win32-x64":"2.5.1"}}
---
