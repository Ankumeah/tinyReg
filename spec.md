Based on [https://github.com/opencontainers/distribution-spec/blob/main/spec.md#endpoints](https://github.com/opencontainers/distribution-spec/blob/97274623c11112caa21efb8c52acca3c6b8fa7f1/spec.md#endpoints)


| Method         | API Endpoint                                                   | Implimented |
|----------------|----------------------------------------------------------------|-------------|
| `GET`          | `/v2/`                                                         | Yes         |
| `GET` / `HEAD` | `/v2/<name>/blobs/<digest>`                                    | Yes         |
| `GET` / `HEAD` | `/v2/<name>/manifests/<tag-or-digest>`                         | Yes         |
| `POST`         | `/v2/<name>/blobs/uploads/`                                    | Yes         |
| `POST`         | `/v2/<name>/blobs/uploads/?digest=<digest>`                    | No          |
| `POST`         | `/v2/<name>/blobs/uploads/?digest-algorithm=<algorithm>`       | No          |
| `PATCH`        | `<blob-push-location>`                                         | No          |
| `PUT`          | `<blob-push-location>?digest=<digest>`                         | Yes         |
| `PUT`          | `/v2/<name>/manifests/<tag-or-digest>`                         | Yes         |
| `PUT`          | `/v2/<name>/manifests/<digest>?tag=1&tag=2&tag=3`              | No          |
| `GET`          | `/v2/<name>/tags/list`                                         | No          |
| `GET`          | `/v2/<name>/tags/list?n=<integer>&last=<tagname>`              | No          |
| `DELETE`       | `/v2/<name>/manifests/<tag-or-digest>`                         | No          |
| `DELETE`       | `/v2/<name>/blobs/<digest>`                                    | No          |
| `POST`         | `/v2/<name>/blobs/uploads/?mount=<digest>&from=<other_name>`   | No          |
| `GET`          | `/v2/<name>/referrers/<digest>`                                | No          |
| `GET`          | `/v2/<name>/referrers/<digest>?artifactType=<artifactType>`    | No          |
| `GET`          | `<blob-push-location>`                                         | No          |
| `DELETE`       | `<blob-push-location>`                                         | No          |

