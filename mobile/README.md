# Snailey Walker Rewards - Mobile App

## Ejecución Local y Desarrollo

La aplicación está diseñada para compilar dinámicamente apuntando al entorno correcto utilizando la variable `API_BASE`. 

Hemos provisto scripts de acceso directo en la carpeta `/scripts`:

1. **Emulador Android (10.0.2.2)**
   ```bash
   ./scripts/run-android.sh
   ```

2. **Simulador iOS (localhost)**
   ```bash
   ./scripts/run-ios.sh
   ```

3. **Dispositivo Físico (vía LAN)**
   ```bash
   ./scripts/run-device.sh 192.168.x.x
   ```
   *(Reemplazar con la IP local de la computadora donde corre el backend en Go).*

## Compilación para Producción (Release)

Para generar los binarios apuntando a la API en producción (`https://api.snaileywalker.com`), usar el `Makefile`:

```bash
make build-android
make build-ios
```
