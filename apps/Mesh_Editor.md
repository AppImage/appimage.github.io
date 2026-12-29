---
layout: app

permalink: /Mesh_Editor/
description: "A free, open-source 3D modeling studio powered by Babylon.js. Create, edit, sculpt, retopologize and optimize 3D assets with optional AI assistance. Available on desktop, web & touch devices (iPad/iPhone/Android), Electron app and embeddable Web Component. Supports GLB, GLTF, OBJ, STL and PLY."
license: "Apache-2.0"

icons:
  - Mesh_Editor/icons/512x512/mesheditor.png

screenshots:
  - Mesh_Editor/screenshot.png

authors:
  - name: "peer2p"
    url: "https://github.com/peer2p"

links:
  - type: GitHub
    url: peer2p/mesheditor
  - type: Download
    url: https://github.com/peer2p/mesheditor/releases

desktop:
  Desktop Entry:
    Name: Mesh Editor
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: mesheditor
    StartupWMClass: Mesh Editor
    X-AppImage-Version: 1.20.0
    Comment: A free, open-source 3D modeling studio powered by Babylon.js. Create, edit,
      sculpt, retopologize and optimize 3D assets with optional AI assistance. Available
      on desktop, web & touch devices (iPad/iPhone/Android), Electron app and embeddable
      Web Component. Supports GLB, GLTF, OBJ, STL and PLY.
    Categories: Graphics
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
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"mesheditor","version":"1.20.0","description":"A free, open-source 3D modeling studio powered by Babylon.js. Create, edit, sculpt, retopologize and optimize 3D assets with optional AI assistance. Available on desktop, web & touch devices (iPad/iPhone/Android), Electron app and embeddable Web Component. Supports GLB, GLTF, OBJ, STL and PLY.","private":false,"main":"electron/main.js","module":"dist-lib/esm/index.js","types":"dist-lib/esm/index.d.ts","exports":{".":{"types":"./dist-lib/esm/index.d.ts","import":"./dist-lib/esm/index.js","require":"./dist-lib/index.umd.js","default":"./dist-lib/esm/index.js"},"./standalone":"./dist-lib/standalone/mesheditor-element.bundle.js","./style.css":"./dist-lib/mesheditor.css","./mesheditor.css":"./dist-lib/mesheditor.css"},"publishConfig":{"access":"public"},"repository":{"type":"git","url":"https://github.com/peer2p/mesheditor.git"},"homepage":"https://peer2p.github.io/mesheditor/","bugs":{"url":"https://github.com/peer2p/mesheditor/issues"},"files":["dist-lib/esm","dist-lib/index.umd.js","dist-lib/mesheditor.css","dist-lib/mesheditor.css.map","dist-lib/standalone/mesheditor-element.bundle.js","src/mesheditor.css","skills","README.md"],"author":"daniel.peer@gmx.net","license":"Apache-2.0","peerDependencies":{"@babylonjs/core":">=9.29.0","@babylonjs/loaders":">=9.29.0","@babylonjs/materials":">=9.29.0","@babylonjs/serializers":">=9.29.0"},"dependencies":{"@babylonjs/core":">=9.29.0","@babylonjs/loaders":">=9.29.0","@babylonjs/materials":">=9.29.0","@babylonjs/serializers":">=9.29.0","@codemirror/autocomplete":"^6.20.4","@codemirror/commands":"^6.11.2","@codemirror/lang-javascript":"^6.2.5","@codemirror/lang-json":"^6.0.2","@codemirror/language":"^6.13.1","@codemirror/legacy-modes":"^6.5.5","@codemirror/search":"^6.7.3","@codemirror/state":"^6.7.6","@codemirror/view":"^6.44.5","@lezer/highlight":"^1.2.5","chart.js":"^4.6.4","dat.gui":"^0.7.9","earcut":"2.2.4","lucide":"^1.76.0","marked":"^18.1.2","three":"^0.187.0","tippy.js":"^6.3.7"}}
---
