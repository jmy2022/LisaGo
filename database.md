```shell
docker pull postgres:16.9
```


```shell
docker run -d \
--name pgsql \
-e POSTGRES_PASSWORD=root \
-e POSTGRES_USER=whatsup \
-e POSTGRES_DB=lisa \
-p 15432:5432 \
-v pgdata:/var/lib/postgresql/data \
postgres:16.9
```
