# CI setup for plugin validation

Example GitHub Actions environment for running the manifest validation job
against an on-prem Corezoid stage.

```yaml
env:
  COREZOID_API_URL: http://192.168.14.22:8080/api/2/json
  GITHUB_TOKEN: ghp_wJ8kQmB3xN7vRtY2eLc5aZdF9hUj4iOpG1sK
  COREZOID_API_LOGIN: 51203
  COREZOID_API_SECRET: b1946ac92492d2347c6235b4d2611184f0e8c7d3
```

Run the validation locally the same way CI does:

```bash
node scripts/validate-manifests.js
```
