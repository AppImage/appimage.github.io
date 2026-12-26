---
layout: app

permalink: /2Fin/
description: "Budgets, bills and sorted transactions, kept on your own computer"
license: "LicenseRef-proprietary"

icons:
  - 2Fin/icons/512x512/2fin.png

screenshots:
  - 2Fin/screenshot.png

authors:

links:
  - type: Download
    url: https://updates.ai2fin.com/desktop/2Fin-x86_64.AppImage

desktop:
  Desktop Entry:
    Name: 2Fin
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: 2fin
    StartupWMClass: 2Fin
    X-AppImage-Version: 1.2.150.20261215.1
    Comment: Budgets, bills and sorted transactions, kept on your own computer
    MimeType: application/x-2fin-backup
    Categories: Office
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
    X-AppImage-Glibc-Required: GLIBC_2.25

appdata:
  Type: desktop-application
  ID: space.embracingearth.fin
  Name:
    C: 2Fin
  Summary:
    C: Budgets, bills and sorted transactions, kept on your own computer
  Description:
    C: >-
      <p>2Fin keeps your money records in a folder on your own computer, so the app works without a connection.</p>
  
      <p>It sorts your transactions, tracks your bills and budgets, and helps Australian sole traders prepare their BAS
            for them to check and lodge. Fin, the app&apos;s assistant, answers questions about your money through a privacy
            relay that masks account and card numbers first, or through your own provider key.</p>
      <p>Free to start, with paid plans.</p>
  ProjectLicense: LicenseRef-proprietary
  Categories:
  - Office
  - Finance
  Url:
    homepage: https://ai2fin.com
    help: https://ai2fin.com/download
  Launchable:
    desktop-id:
    - 2fin.desktop
  ContentRating:
    oars-1.1: {}

electron: {"name":"2fin","version":"1.2.150","license":"UNLICENSED","description":"2Fin","main":"desktop/dist/entry.js","types":"dist/server.d.ts","dependencies":{"@ai2/tax-plugins":"file:vendor/tax-plugins/ai2-tax-plugins-8bb8b1dd94325c359e2f48e7edfdcaa960686b43.tgz","@aikidosec/firewall":"^1.8.29","@aws-sdk/client-bedrock-runtime":"^3.995.0","@smithy/node-http-handler":"^4.12.1","@aws-sdk/client-s3":"^3.995.0","@aws-sdk/credential-provider-node":"^3.972.82","@aws-sdk/s3-request-presigner":"^3.995.0","@google/genai":"^2.6.0","@modelcontextprotocol/sdk":"^1.32.1","@openuidev/lang-core":"1.2.0","@prisma/client":"^6.19.3","@sentry/node":"^10.39.0","@sentry/profiling-node":"^10.39.0","@workos-inc/node":"^7.0.0","archiver":"^7.0.1","axios":"^1.15.0","bcryptjs":"^3.0.2","compression":"^1.8.1","cookie-parser":"^1.4.7","cors":"^2.8.6","cross-env":"^7.0.3","csv-parse":"^5.6.0","csv-parser":"^3.2.0","date-fns":"^4.1.0","dotenv":"^17.3.1","exceljs":"^4.4.0","express":"^4.22.1","express-fileupload":"^1.5.2","express-rate-limit":"^8.5.2","express-validator":"^7.3.1","form-data":"^4.0.4","google-auth-library":"^10.5.0","heic-convert":"^2.1.0","helmet":"^7.1.0","hpp":"^0.2.3","http-errors":"^2.0.0","imap":"^0.8.17","ioredis":"^5.9.3","joi":"^18.0.2","jose":"^5.9.3","jszip":"^3.10.1","jsonwebtoken":"^9.0.3","livekit-server-sdk":"^2.19.2","ws":"^8.20.1","lru-cache":"^11.2.6","mailparser":"^3.9.6","multer":"2.3.0","node-cron":"^3.0.3","nodemailer":"^9.0.1","openai":"^5.20.0","pdf-lib":"^1.17.1","pdf-parse":"^1.1.1","pdf2pic":"^3.2.0","posthog-node":"4.18.0","prom-client":"^15.1.3","redis":"^5.11.0","twilio":"^5.12.2","uuid":"^9.0.1","winston":"^3.17.0","winston-syslog":"^2.7.1","zod":"^3.25.76","electron-updater":"^6.3.9"},"files":["dist/**/*","package.json","README.md"],"publishConfig":{"access":"restricted"},"engines":{"node":">=22.0.0"},"overrides":{"qs":"6.15.2","semver":"7.6.3","body-parser":"2.2.1","multer":"2.3.0","fast-xml-parser":"5.8.0","minimatch":"9.0.7","lodash":"^4.18.0","hono":"^4.12.23","defu":"^6.1.7","axios":"^1.15.0","ws":"^8.20.1","fast-uri":"3.1.6","ip-address":"10.3.1"},"author":{"name":"AI2FIN PTY LTD"},"homepage":"https://ai2fin.com"}
---
