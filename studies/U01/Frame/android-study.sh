#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
sdk="$ANDROID_HOME/platforms/android-35/android.jar"
bt="$ANDROID_HOME/build-tools/35.0.0"
work=$(mktemp -d)
mkdir "$work"/{classes,assets,dex}
cp out/AndroidLocal.html "$work/assets/"
cp FrameActivity.java "$work/"
if [[ ${1:-} == hosted ]]; then
  sed -i 's/boolean HOSTED = false/boolean HOSTED = true/' "$work/FrameActivity.java"
fi
dest="$PWD"
cd "$work"
python3 - "$dest/out/devices.json" <<'PY'
import json,re,sys
games=[dict(id=g['id'],pkg=g['pkg']) for g in json.load(open(sys.argv[1])) if g['pkg']]
assert len(games)==len(set(g['pkg'] for g in games))>=89
assert all(re.fullmatch(r'[A-Za-z][\w]*(\.[\w]+)+',g['pkg']) for g in games)
json.dump(games,open("assets/packages.json","w"))
queries=''.join('<package android:name="'+g['pkg']+'"/>' for g in games)
open('AndroidManifest.xml','w').write(f"""<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="study.routerx.frame">
<uses-sdk android:minSdkVersion="28" android:targetSdkVersion="35"/>
<queries>{queries}</queries>
<application android:allowBackup="false" android:usesCleartextTraffic="false" android:label="Frame · U01" android:icon="@android:drawable/ic_menu_gallery" android:theme="@android:style/Theme.Material.NoActionBar">
<activity android:name=".FrameActivity" android:exported="true">
<intent-filter><action android:name="android.intent.action.MAIN"/><category android:name="android.intent.category.LAUNCHER"/></intent-filter>
</activity></application></manifest>""")
PY
javac -source 8 -target 8 -classpath "$sdk" -d classes FrameActivity.java
"$bt/d8" --min-api 28 --lib "$sdk" --output dex classes/study/routerx/frame/*.class
"$bt/aapt2" link -I "$sdk" --manifest AndroidManifest.xml -A assets -o frame.apk
(cd dex && zip -q ../frame.apk classes.dex)
"$bt/zipalign" -f 4 frame.apk aligned.apk
export RX_TEST_PASSWORD
RX_TEST_PASSWORD="$(openssl rand -hex 16)"
keytool -genkeypair -keystore review.p12 -storepass:env RX_TEST_PASSWORD -alias study -dname "CN=Disposable Review" -keyalg RSA -validity 30
"$bt/apksigner" sign --ks review.p12 --ks-pass env:RX_TEST_PASSWORD --out study.apk aligned.apk
"$bt/apksigner" verify study.apk
if [[ ${1:-} == hosted ]]; then
  adb install study.apk
  adb shell am start -W -n study.routerx.frame/.FrameActivity
  for i in {1..30}; do
    output=$(adb logcat -d -s FrameCheck:I)
    if grep -q 'PackageManager fixture passed' <<< "$output" && grep -q 'offline view ready' <<< "$output"; then
      echo "PackageManager icon and offline Frame WebView passed"
      adb shell dumpsys meminfo study.routerx.frame | grep -E "TOTAL PSS|TOTAL RSS|TOTAL "
      exit 0
    fi
    sleep 1
  done
  adb logcat -d -s FrameCheck:I
  echo "Android icon or view check incomplete"
  exit 1
else
  cp study.apk "$dest/out/Frame-study.apk"
fi
