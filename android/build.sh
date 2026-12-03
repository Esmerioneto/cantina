#!/usr/bin/env bash
# Gera android/Cantina.apk (arm64). Uso: android/build.sh
# Requer Go, JDK e Android SDK (build-tools + platform). Sem Gradle.
set -euo pipefail
cd "$(dirname "$0")"
SDK=${ANDROID_HOME:-$HOME/Android/Sdk}
BT=$(ls -d "$SDK"/build-tools/* | sort -V | tail -1)
JAR=$(ls -d "$SDK"/platforms/android-*/android.jar | sort -V | tail -1)
OUT=build
VERSION_CODE=$(date +%y%m%d%H)   # sempre crescente: permite atualizar por cima
VERSION_NAME=1.0.$(date +%Y%m%d)

rm -rf "$OUT" && mkdir -p "$OUT"/apk/lib/arm64-v8a "$OUT"/gen "$OUT"/classes "$OUT"/dex

echo "» servidor Go"
(cd .. && CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -trimpath -ldflags="-s -w -X main.version=$VERSION_NAME" -o android/$OUT/apk/lib/arm64-v8a/libcantina.so .)

echo "» recursos"
"$BT"/aapt2 compile --dir res -o "$OUT"/res.zip
"$BT"/aapt2 link -o "$OUT"/base.apk -I "$JAR" --manifest AndroidManifest.xml --java "$OUT"/gen "$OUT"/res.zip \
  --min-sdk-version 29 --target-sdk-version 34 --version-code "$VERSION_CODE" --version-name "$VERSION_NAME"

echo "» java"
javac -nowarn --release 11 -classpath "$JAR" -d "$OUT"/classes $(find src "$OUT"/gen -name '*.java')
"$BT"/d8 --release --min-api 29 --lib "$JAR" --output "$OUT"/dex $(find "$OUT"/classes -name '*.class')

echo "» empacotando"
cp "$OUT"/base.apk "$OUT"/unsigned.apk
(cd "$OUT"/dex && zip -q ../unsigned.apk classes.dex)
(cd "$OUT"/apk && zip -qr ../unsigned.apk lib)
"$BT"/zipalign -f -p 4 "$OUT"/unsigned.apk "$OUT"/aligned.apk

# Chave de assinatura: GUARDE cantina.jks e cantina.jks.senha. Sem elas não dá para atualizar o app instalado.
if [ ! -f cantina.jks ]; then
  head -c 18 /dev/urandom | base64 | tr -d '/+=' > cantina.jks.senha
  keytool -genkeypair -keystore cantina.jks -storepass:file cantina.jks.senha -keypass:file cantina.jks.senha \
    -alias cantina -keyalg RSA -keysize 3072 -validity 10000 -dname "CN=Cantina" >/dev/null
  echo "  chave nova criada: android/cantina.jks (faça cópia de segurança!)"
fi
"$BT"/apksigner sign --ks cantina.jks --ks-pass file:cantina.jks.senha --out Cantina.apk "$OUT"/aligned.apk
"$BT"/apksigner verify Cantina.apk
echo "» pronto: android/Cantina.apk  (versão $VERSION_NAME / $VERSION_CODE, $(du -h Cantina.apk | cut -f1))"
