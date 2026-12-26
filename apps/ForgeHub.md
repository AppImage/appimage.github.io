---
layout: app

permalink: /ForgeHub/
description: "Desktop app for ComfyUI workflows on Runpod Serverless"

icons:
  - ForgeHub/icons/1024x1024/forgehub-app.png

screenshots:
  - ForgeHub/screenshot.png

authors:
  - name: "huchukato"
    url: "https://github.com/huchukato"

links:
  - type: GitHub
    url: huchukato/ForgeHub
  - type: Download
    url: https://github.com/huchukato/ForgeHub/releases

desktop:
  Desktop Entry:
    Name: ForgeHub
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: forgehub-app
    StartupWMClass: ForgeHub
    X-AppImage-Version: 0.2.11
    Comment: Desktop app for ComfyUI workflows on Runpod Serverless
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

electron: {"name":"forgehub-app","version":"0.2.11","private":true,"description":"Desktop app for ComfyUI workflows on Runpod Serverless","author":"huchukato","homepage":"https://github.com/huchukato/ForgeHub","main":"dist-electron/electron/main.js","dependencies":{"clsx":"^2.1.1","lucide-react":"^1.51.0","react":"^18.3.1","react-dom":"^18.3.1"},"changelog":"## 0.2.4\n\n- Qwen Image 2.1 T2I: added ModelAttentionBackend (Qwen attention) and a detail LoRA (`elusarcas-qwen2-1-detailer-v1`, 0.7) to the chain; added Monitor/Run Timer/Label UI nodes; negative prompt populated from the wildcard; `char/favchar` → `char/rndmcharlb` (re-roll); `enhancement_style` \"Qwen Image T2I\" → \"QWEN › Txt2img\"; `style_tag` → \"None\"\n- Qwen Image 2.1 Edit: headswap recipe now renders a `prosheet` character reference sheet\n- Fixed the Qwen Image 2.1 T2I Style tag meta reference (stale enhancer id `544:484` → `544:549`)\n- Refreshed app icons\n- ForgerHub frontend: bumped version to 0.2.4\n\n## 0.2.3\n\n## 0.2.3\n\n- Updated MMH3 workflows: replaced turbo LoRA nodes with integrated turbo models\n- Fixed model references: `Minimax-h3_Singularity_ref2va_Pruned_v1.3_int8.safetensors` → `PRISM_DMAD_PDMD_int8.safetensors`, `minimax_h3_fl2va_pruned_int8_convrot.safetensors` → `10Eros_Max_h3_8stepTURBO_beta7_fix1-native_int8_protected_edges_HQ.safetensors`\n- Added LoRA style downloads to manifest: `h3-realism-people-t2v-i2v-r2v.safetensors` (realism) and `h3_character_swap.safetensors` (char_swap)\n- Pulito manifest `models-manifest.txt`: rimosse sezioni commentate non più attive\n- ForgerHub frontend: bumped version to 0.2.3\n\n## 0.2.2\n\n- Initial release with MMH3 integration, RunPod serverless support, ForgeHub GUI\n"}
---
