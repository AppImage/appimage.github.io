---
layout: app

permalink: /KlausVibe/
description: "KlausVibe Desktop App"
license: "Apache-2.0"

icons:
  - KlausVibe/icons/128x128/klausvibe.png

screenshots:
  - KlausVibe/screenshot.png

authors:
  - name: "deepvibe-eu"
    url: "https://github.com/deepvibe-eu"

links:
  - type: GitHub
    url: deepvibe-eu/KlausVibe
  - type: Download
    url: https://github.com/deepvibe-eu/KlausVibe/releases

desktop:
  Desktop Entry:
    Name: KlausVibe
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: klausvibe
    StartupWMClass: klausvibe
    X-AppImage-Version: 1.0.8
    Comment: KlausVibe Desktop App
    MimeType: x-scheme-handler/zcode
    Categories: Development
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"@zcode/desktop","version":"1.0.8","private":true,"description":"KlausVibe Desktop App","author":{"name":"DeepVibe (RheaOS)","email":"me@deepvibe.eu"},"type":"module","main":"out/main/index.js","dependencies":{"@arms/rum-electron":"^0.0.3","@babel/runtime":"^7.24.5","@fiahfy/icns":"^0.0.7","@larksuiteoapi/node-sdk":"1.61.1","@lydell/node-pty-linux-arm64":"1.2.0-beta.10","@lydell/node-pty-linux-x64":"1.2.0-beta.10","@opentelemetry/api":"1.9.1","@opentelemetry/exporter-metrics-otlp-proto":"0.214.0","@opentelemetry/exporter-trace-otlp-proto":"0.214.0","@opentelemetry/resources":"2.6.1","@opentelemetry/sdk-metrics":"2.6.1","@opentelemetry/sdk-trace-base":"2.6.1","@zcode/client":"workspace:*","@zcode/provider":"workspace:*","@zcode/provider-node":"workspace:*","@zcode/rpc":"workspace:*","@zcode/server":"workspace:*","@zcode/services":"workspace:*","@zcode/shared":"workspace:*","@zcode/ui":"workspace:*","@zcode/zcode-cua":"workspace:*","electron-updater":"^6.8.3","module-details-from-path":"^1.0.4","node-forge":"^1.4.0","node-pty":"^1.0.0","playwright-core":"1.59.1","react":"^19.2.4","react-dom":"^19.2.4","semver":"^7.7.4","ssh2":"^1.16.0","undici":"^6.23.0","ws":"^8.20.0","yaml":"^2.9.0","yauzl":"^3.3.0","yazl":"^3.3.1"},"productName":"KlausVibe","zcodeProductFlavor":"klaus","homepage":"https://deepvibe.eu"}
---
