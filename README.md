# tinyReg

![logo](./logo.png)

tinyReg as the name implies, is a tiny and minimal [OCI registory](https://www.ibm.com/think/topics/container-registry)

## Use case
tinyReg is in no way a registory to use at scale.
It only impliments very basic features, it is expected to be
used as personal registory or an internal tool

## How to run
> [!NOTE]
> Check [example.env](./example.env) for specific settings

- Compile from source
  > [!NOTE]
  > [go](https://go.dev) is required

  ```sh
  go build -ldflags='-s -w' -o tinyreg .
  ./tinyreg
  ```

- Build Docker image
  > [!NOTE]
  > Requires [docker](https://www.docker.com/)
  ```sh
  docker build . -t tinyreg
  docker run --name tinyreg -p 8000:8000 -e HOST=0.0.0.0:8000 -v ./build:/opt/tinyreg/storage tinyreg
  ```

## What is supported
Check [spec.md](./spec.md)

## Hold on a minute.. where is auth?
There is none (atleast for now). If you want auth then you will have
to use a reverse proxy that handles that for you

_orrrrrrrrrrrr_

You couldddd mabey, just mabey fork this repo and impliment it
and while you are at it might as well star this repo _wink wink_

Good luck!
