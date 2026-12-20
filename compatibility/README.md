# Compatibility snapshot · 20 December 2026

[Download the SQLite database](catalog.sqlite) and open it read-only in a SQLite viewer. The desktop binary embeds only the compact index in `tags.json.gz`. No model weights or user hardware records are included.

## What the tables cover

| Table | Contents |
| --- | --- |
| families, variants | 286 families from the [Ollama library](https://ollama.com/library) plus a community Heretic GGUF family. 7,799 tags include aliases. 7,491 are local candidates. Cloud, MLX and specialized formats are separated. |
| model_cards | Language and license hints for 20 example model cards. Blank means unknown. Never assume that a family shares one license or that every training language is supported equally. |
| hardware | 586 reference rows covering NVIDIA compute capability, AMD platform lists, Intel Vulkan APIs, Apple configurations and generic CPU paths. Some devices appear on more than one platform. |
| pci_candidates | 2,014 PCI vendor/device labels selected by name. Require a display class check and a runtime probe. A PCI match cannot tell you usable memory or driver compatibility. See [NOTICE.txt](NOTICE.txt). |
| benchmark_reference | 431 community results from llama.cpp. Compare only like-for-like tests. The desktop estimator never transfers these speeds to unrelated models. |
| scenarios, estimates | 79 registry manifests × 16 simulated workloads × 3 profiles × 2 contexts. All 7,584 rows are estimates. No physical device was tested for this snapshot. |
| sources | URLs and SHA-256 of the source responses. Tags and upstream references may change. |

A manifest size is the sum of the layer sizes. Other rows use the upper end of the displayed download range. The quantization hint is parsed from the tag. Roles and policy indicators are coarse filters. The `manual_only` view covers community review and uncensored claims. These labels describe how models are presented and do not establish their behavior. A manifest check establishes availability at collection time only.

## Examples

Find model candidates while an editor and a browser share an 8 GiB GPU.

```sql
SELECT tag, need_mib, status, path, reason
FROM estimates
WHERE scenario = '8g_office' AND profile = 'balanced'
  AND ctx = 4096 AND manual = 0 AND status = 'estimated'
ORDER BY need_mib;
```

Compare models that require manual review across workloads.

```sql
SELECT e.tag, e.scenario, e.status, e.need_mib, e.reason
FROM estimates e JOIN manual_only m ON m.tag = e.tag
WHERE e.profile = 'eco' AND e.ctx = 8192
ORDER BY e.tag, e.scenario;
```

## Memory assumptions

The estimate is a conservative starting point for one cold text request. The proxy in MiB is 1.08 × model size + 384 + max(256, 0.08 × size) × context / 4096. It does not model exact KV layout, cache precision, image tokens, prompt batching or multi-GPU sharding. Check [Ollama context length](https://docs.ollama.com/context-length) and [loaded model data](https://docs.ollama.com/api/ps) after loading. High utilization or insufficient free RAM yields a wait recommendation. CPU offload needs manual review.

| Profile | Free RAM kept aside | Free VRAM kept aside | Busy threshold for CPU or GPU |
| --- | ---: | ---: | ---: |
| Eco | 4 GiB | 1.5 GiB | 70% |
| Balanced | 3 GiB | 1 GiB | 80% |
| Performance | 1.5 GiB | 0.5 GiB | 90% |

Shared-memory profiles count RAM once. The live preview uses currently available memory and does not reclaim the active model. The preview checks 4K context. Agent Mode checks an 8K cold load and rechecks available resources between stages. Web, memory and document requests can use 8K. Profiles are advisory, not process limits. The Windows installer still offers the original five-model setup. Disk space, CPU instruction support, driver versions and inference speed must be checked separately.

## Evidence and maintenance

- [Ollama hardware support](https://docs.ollama.com/gpu), [Windows](https://docs.ollama.com/windows), [macOS](https://docs.ollama.com/macos), [NVIDIA](https://developer.nvidia.com/cuda-gpus), [legacy CUDA](https://developer.nvidia.com/cuda-legacy-gpus) and [Intel APIs](https://www.intel.com/content/www/us/en/support/articles/000005524/processors.html). Hardware listings describe candidates. CPU and GPU acceleration depend on the installed runtime.
- llama.cpp community tables for [CUDA](https://github.com/ggml-org/llama.cpp/discussions/15013), [ROCm](https://github.com/ggml-org/llama.cpp/discussions/15021) and [Vulkan](https://github.com/ggml-org/llama.cpp/discussions/10879) use Llama 2 7B Q4_0, pp512 and tg128. [Apple Silicon](https://github.com/ggml-org/llama.cpp/discussions/4167) uses the LLaMA 7B Q4_0 columns. Revisions and attention settings vary.
- For a local benchmark record the runtime, exact model digest, device, driver, context, cache type, peak RAM and VRAM, time to first token and sustained decode speed. Compare cold and warm runs under the same workload. Evaluate answer quality in the user's language separately.
- After updating the reviewed SQLite data, run `python compatibility/export.py`, then `python compatibility/scenarios.py` from the repository root with Go on PATH. Run `go test ./...`. These steps regenerate the index and scenarios offline. They do not refresh upstream metadata.
