# BFF Connect client

This API speaks **Connect** (`panchang.v1.*`). The BFF should use a **generated Connect client** with **binary protobuf**, not hand-rolled REST JSON.

## Contract

| Item | Location |
|------|----------|
| Protos | [`proto/panchang/v1/*.proto`](../proto/panchang/v1/) in this repo |
| Buf config | [`buf.yaml`](../buf.yaml), [`buf.gen.yaml`](../buf.gen.yaml) |
| Go stubs (this module) | [`gen/panchang/v1`](../gen/panchang/v1/), [`gen/panchang/v1/panchangv1connect`](../gen/panchang/v1/panchangv1connect/) |

Keep the BFF on the **same proto commit** as the API deploy (git submodule, `buf` BSR, or vendored copy).

## Go BFF

```bash
# In the BFF module (or generate from this repo's proto/)
buf generate
```

```go
import (
  "net/http"

  "connectrpc.com/connect"
  panchangv1 "github.com/shrimlum/panchang/gen/panchang/v1"
  "github.com/shrimlum/panchang/gen/panchang/v1/panchangv1connect"
)

client := panchangv1connect.NewPanchangServiceClient(
  http.DefaultClient,
  "http://panchang-api:8080", // cluster base URL, no path suffix
)
resp, err := client.GetDaily(ctx, connect.NewRequest(&panchangv1.GetDailyPanchangRequest{
  Location: &panchangv1.LocationQuery{
    Lat: 27.7172, Lon: 85.324, Tz: "Asia/Kathmandu", Date: "2024-01-15",
  },
}))
```

Attach M2M tokens with a round-tripper or Connect interceptor:

```go
req.Header().Set("Authorization", "Bearer "+token)
```

## TypeScript / Node BFF

Use `@connectrpc/connect` + `@bufbuild/protobuf` generated from the same protos (`buf.gen.yaml` with `protoc-gen-es` / `protoc-gen-connect-es`). Prefer the binary Connect protocol in-cluster; use JSON only for local debugging.

## Cutover checklist

1. Point BFF at API ClusterIP / internal DNS.
2. Generate client from this repo’s `proto/`.
3. Call procedures under `/panchang.v1.<Service>/<Method>`.
4. Send `Authorization: Bearer` with a client id listed in `API_ALLOWED_CLIENTS` (e.g. `panchang-bff`).
5. Remove any leftover `/v1/...` REST callers.

## Rashifal `topics[]` (BFF UI)

After regenerating from `rashifal.proto`, each `SignEntry` includes five life-area cards (`health`, `finance`, `family`, `love`, `career`).

1. Regenerate the Connect client from this repo’s protos (same commit as the API deploy).
2. **Monthly / yearly:** render section list or cards per topic — color by `status`, copy from `blurb_en` / `blurb_ne`, optional details row for `drivers`.
3. **Daily / weekly:** compact chips or hide `neutral` — product choice; API always sends all five.
4. Do not invent long Drik-style paragraphs when drivers are empty; keep one-liners or expand only when `status != neutral`.
5. Deploy API (with `topics`) before BFF, or feature-flag until the field is present.

Smoke/scripts in this repo use Connect **JSON** for convenience; production BFF should use **protobuf**.
