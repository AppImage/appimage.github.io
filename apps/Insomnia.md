---
layout: app

permalink: /Insomnia/
description: "The Collaborative API Design Tool"
license: "Apache-2.0"

icons:
  - Insomnia/icons/128x128/insomnia.png

screenshots:
  - Insomnia/screenshot.png

authors:
  - name: "getinsomnia"
    url: "https://github.com/getinsomnia"

links:
  - type: GitHub
    url: getinsomnia/insomnia
  - type: Download
    url: https://github.com/getinsomnia/insomnia/releases

desktop:
  Desktop Entry:
    Name: Insomnia
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: insomnia
    StartupWMClass: Insomnia
    X-AppImage-Version: 13.5.0
    Comment: The Collaborative API Design Tool
    Categories: Development
    Keywords: GraphQL
    MimeType: x-scheme-handler/insomnia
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

electron: {"name":"insomnia","version":"13.5.0","productName":"Insomnia","private":true,"description":"The Collaborative API Design Tool","homepage":"https://konghq.com","bugs":{"url":"https://github.com/Kong/insomnia/issues"},"repository":{"type":"git","url":"git+https://github.com/Kong/insomnia.git","directory":"packages/insomnia"},"license":"Apache-2.0","author":"Kong <office@konghq.com>","main":"entry.main.min.js","dependencies":{"@apideck/better-ajv-errors":"^0.3.6","@bufbuild/protobuf":"^2.16.0","@connectrpc/connect":"^2.2.0","@connectrpc/connect-node":"^2.2.0","@customerio/cdp-analytics-browser":"^0.5.9","@fortawesome/fontawesome-svg-core":"^6.7.2","@fortawesome/free-brands-svg-icons":"^6.7.2","@fortawesome/free-regular-svg-icons":"^6.7.2","@fortawesome/free-solid-svg-icons":"^6.7.2","@fortawesome/react-fontawesome":"^3.0.2","@getinsomnia/node-libcurl":"3.3.2","@getinsomnia/srp-js":"1.0.0-alpha.1","@grpc/grpc-js":"^1.14.4","@grpc/proto-loader":"^0.7.13","@react-router/fs-routes":"7.18.2","@react-router/node":"7.18.2","@react-router/serve":"7.18.2","@rjsf/core":"6.8.0","@rjsf/utils":"6.8.0","@rjsf/validator-ajv8":"6.8.0","@scalar/json-magic":"0.17.0","@scalar/openapi-parser":"0.29.19","@sentry/electron":"^7.17.0","@stoplight/spectral-core":"^1.23.0","@stoplight/spectral-formats":"^1.9.0","@stoplight/spectral-ref-resolver":"^1.0.5","@stoplight/spectral-ruleset-bundler":"1.7.0","@stoplight/spectral-rulesets":"^1.23.0","@tailwindcss/typography":"^0.5.16","@tanstack/react-query":"^5.101.0","@tanstack/react-virtual":"3.13.12","@xmldom/xmldom":"^0.9.12","acorn":"^8.16.0","acorn-walk":"^8.3.5","ajv":"^8.20.0","apiconnect-wsdl":"2.0.36","assert":"^2.1.0","aws4":"^1.13.2","blakejs":"^1.2.1","buffer":"^6.0.3","chai":"^4.5.0","chai-json-schema":"1.5.1","chardet":"^2.1.0","classnames":"^2.5.1","clone":"^2.1.2","codemirror":"^5.65.19","codemirror-graphql":"^2.2.0","color":"^4.2.3","content-disposition":"^0.5.4","cookie-parser":"^1.4.7","date-fns":"^3.6.0","decompress":"^4.2.1","deep-equal":"2.2.3","diff-match-patch-ts":"^0.6.0","dompurify":"^3.4.17","electron-context-menu":"^3.6.1","electron-updater":"^6.6.2","events":"^3.3.0","fastq":"^1.19.1","fflate":"^0.8.2","graphql":"^16.10.0","graphql-ws":"^5.16.2","grpc-reflection-js":"Kong/grpc-reflection-js#master","gsap":"^3.12.7","hawk":"9.0.2","highlight.js":"^11.11.1","hosted-git-info":"5.2.1","html-entities":"^2.6.0","http-proxy-agent":"^7.0.2","httplease-asap":"^0.6.0","https-proxy-agent":"^7.0.5","httpsnippet":"^3.0.10","iconv-lite":"^0.6.3","isbot":"^5","isomorphic-git":"1.25.7","js-yaml":"^4.1.0","jsdom":"^30.1.2","jshint":"^2.13.6","json-bigint":"^1.0.0","json-order":"^1.1.3","jsonlint-mod-fixed":"1.7.7","jsonpath-plus":"^10.3.0","liquidjs":"^10.27.0","marked":"^5.1.2","mime-types":"^2.1.35","mocha":"^11.7.5","monaco-editor":"^0.52.2","multiparty":"^4.2.3","oauth-1.0a":"^2.2.6","objectpath":"^2.0.0","papaparse":"^5.5.2","quickjs-emscripten":"^0.32.0","react":"^18.3.1","react-aria":"3.43.2","react-aria-components":"^1.12.2","react-dom":"^18.3.1","react-resizable-panels":"^3.0.6","react-router":"7.18.2","react-stately":"3.41.0","react-use":"^17.6.0","shell-path":"^3.1.0","shell-quote":"^1.8.2","socket.io-client":"^4.8.1","swagger-ui-dist":"^5.33.0","tinykeys":"^3.0.0","tough-cookie":"^4.1.4","tweetnacl":"^1.0.3","undici":"^8.12.2","uuid":"^11.1.1","vkbeautify":"^0.99.3","ws":"^8.18.1","xpath":"0.0.34","yaml":"^2.7.1","zod":"^3.25.75"},"optionalDependencies":{"@kong/insomnia-plugin-ai":"^1.0.14","@kong/insomnia-plugin-external-vault":"0.1.6"},"dev":{"dev-server-port":3334},"bin":{"insomnia":"bin/yarn-standalone.js"}}
---
