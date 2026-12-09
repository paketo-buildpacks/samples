# Pre-compiled Java Sample Application

See [prerequisites](https://paketo.io/docs/howto/java/#prerequisites) of this sample.

The application is the [Maven sample](../maven), compiled into an executable JAR before `pack` gets it.

## Building

```bash
(cd ../maven && ./mvnw package)
pack build applications/jar --path ../maven/target/demo-0.0.1-SNAPSHOT.jar
```

### Advanced

You can also select a specific builder and control the JVM version by passing additional arguments:

```bash
pack build applications/jar --path ../maven/target/demo-0.0.1-SNAPSHOT.jar --builder paketobuildpacks/ubuntu-resolute-builder --env BP_JVM_VERSION=17
```

## Running

```bash
docker run --rm --tty --publish 8080:8080 applications/jar
```

## Viewing

```bash
curl -s http://localhost:8080/actuator/health | jq .
```
