
## Despliegue en AWS

Las mismas cuatro imágenes se publican en Amazon ECR y se ejecutan en Amazon ECS con AWS Fargate, conectadas a una instancia de Amazon RDS con MySQL. Cada API usa su propia base de datos dentro de esa instancia, y los registros se consultan en CloudWatch.

| Recurso | Nombre |
|---------|--------|
| Repositorios ECR | users-api, auth-api, orders-api, products-api |
| Clúster ECS | microservicios-cluster |
| Definiciones de tarea | users-api-task, auth-api-task, orders-api-task, products-api-task |
| Base de datos RDS | microservicios-db (MySQL) |
| Grupo de seguridad de las APIs | ecs-sg, entrada TCP 8000 a 8003 |

### Selección de la base de datos

El código es el mismo en local y en AWS. La base se elige con variables de entorno. Si DB_TYPE no existe o vale sqlite, la API usa SQLite. Si vale mysql, usa RDS.

| Variable | Descripción |
|----------|-------------|
| DB_TYPE | sqlite o mysql |
| DB_HOST | Punto de enlace de la instancia RDS |
| DB_USER | Usuario de RDS |
| DB_PASSWORD | Contraseña de RDS, se define en la definición de tarea y no se sube al repositorio |
| DB_NAME | Base de datos de cada API |

| API | DB_NAME |
|-----|---------|
| users-api | users_db |
| auth-api | auth_db |
| orders-api | orders_db |
| products-api | products_db |

Cuando DB_TYPE es mysql, cada API crea su base de datos y sus tablas al iniciar.

### Publicar las imágenes en ECR

Reemplazar ID_CUENTA por el número de cuenta de AWS.

```
aws ecr get-login-password --region us-east-1 | docker login --username AWS --password-stdin ID_CUENTA.dkr.ecr.us-east-1.amazonaws.com
docker tag microservicios-users-api:latest ID_CUENTA.dkr.ecr.us-east-1.amazonaws.com/users-api:latest
docker push ID_CUENTA.dkr.ecr.us-east-1.amazonaws.com/users-api:latest
```

El mismo proceso se repite con auth-api, orders-api y products-api.

### Red y permisos

- El grupo de seguridad ecs-sg permite la entrada por los puertos 8000 a 8003 y se asigna a los cuatro servicios.
- El grupo de seguridad de RDS permite la entrada por el puerto 3306 únicamente desde ecs-sg.
- Las tareas usan un rol de ejecución de ECS para descargar las imágenes de ECR y enviar los registros a CloudWatch.

### Servicios en Fargate

Cada servicio ejecuta una tarea con 0.5 vCPU y 1 GB de memoria, con IP pública activada. Cada definición de tarea expone el puerto de su API y define las cinco variables de entorno de la tabla anterior.