---
layout: app

permalink: /ProcessFlow_Architect/
description: "A comprehensive application designed to model, visualize, and manage process flows within complex architectural environments. It enables users to define end-to-end workflows"
license: "Apache-2.0"

icons:
  - ProcessFlow_Architect/icons/1024x1024/processflow-architect.png

screenshots:
  - ProcessFlow_Architect/screenshot.png

authors:
  - name: "raalzate"
    url: "https://github.com/raalzate"

links:
  - type: GitHub
    url: raalzate/processflow-architect
  - type: Download
    url: https://github.com/raalzate/processflow-architect/releases

desktop:
  Desktop Entry:
    Name: Processflow-Architect
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: processflow-architect
    StartupWMClass: Processflow-Architect
    X-AppImage-Version: 0.28.0
    Comment: A comprehensive application designed to model, visualize, and manage process
      flows within complex architectural environments. It enables users to define end-to-end
      workflows
    Categories: Utility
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

electron: {"name":"processflow-architect","version":"0.28.0","private":true,"license":"Apache-2.0","description":"A comprehensive application designed to model, visualize, and manage process flows within complex architectural environments. It enables users to define end-to-end workflows","author":"Raúl A. Alzate <alzategomez.raul@gmail.com>","copyright":"Copyright © 2025-2026 Raúl A. Alzate","main":"build/main.js","dependencies":{"@hookform/resolvers":"^7.0.12","@litert-lm/core":"^0.20.1","@mermaid-js/mermaid-cli":"^12.2.0","@modelcontextprotocol/sdk":"^1.32.2","@number0/iroh":"^1.2.0","@puppeteer/browsers":"^3.3.1","@radix-ui/react-accordion":"^1.3.3","@radix-ui/react-alert-dialog":"^1.2.3","@radix-ui/react-checkbox":"^1.4.3","@radix-ui/react-dialog":"^1.1.6","@radix-ui/react-dropdown-menu":"^2.2.3","@radix-ui/react-label":"^2.1.19","@radix-ui/react-popover":"^1.3.3","@radix-ui/react-progress":"^1.2.3","@radix-ui/react-scroll-area":"^1.4.2","@radix-ui/react-select":"^2.4.3","@radix-ui/react-separator":"^1.2.2","@radix-ui/react-slot":"^1.5.2","@radix-ui/react-tabs":"^1.2.3","@radix-ui/react-toast":"^1.3.3","@radix-ui/react-tooltip":"^1.4.3","class-variance-authority":"^0.7.1","clsx":"^2.1.1","d3":"^7.9.2","dotenv":"^18.0.10","electron-serve":"^3.0.1","electron-updater":"^6.8.11","lucide-react":"^1.88.0","md-to-pdf":"^5.2.4","mermaid":"^12.4.1","next":"^15.5.29","pdfjs-dist":"^6.5.438","puppeteer":"^25.16.0","react":"^19.3.1","react-dom":"^19.3.1","react-hook-form":"^7.93.0","tailwind-merge":"^3.7.3","tesseract.js":"^7.0.0","yjs":"^13.6.33","zod":"^4.6.7"},"overrides":{"onnxruntime-node":"1.24.3","onnxruntime-common":"^1.23.2","next":{"postcss":"^8.5.29"},"md-to-pdf":{"chokidar":"^4.0.3"},"@headlessui/tailwindcss":{"tailwindcss":"$tailwindcss"},"brace-expansion@5":"^5.0.12","tar":"^8.1.9","semver@7":"^7.8.6","app-builder-lib":{"minimatch":"^11.0.13"},"@electron/asar":"^4.3.4","@electron/universal":"^3.0.6","temp":{"rimraf":"^6.1.5"}}}
---
