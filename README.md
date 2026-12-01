# OpenEUCustoms

**Български** · [English](#english)

OpenEUCustoms е свободно локално десктоп приложение за подготовка на митнически декларации. Активният модул е **България — МИСВ, внос H1**. Европейското ядро моделира данни по Приложение Б към Митническия кодекс на Съюза. H7 има отделна официална спецификация и е следващ набор за добавяне. Общността може да добавя други държави и режими чрез адаптери.

## Работа с декларация

1. Стартирайте изпълнимия файл за вашата система. Изберете **Търговски внос**, **Лично имущество** или **Празна декларация**. Можете и да клонирате чернова или да отворите съществуващ BG415A XML.
2. Попълнете участниците и стоковите позиции във водения режим. Използвайте локални профили и търсенето на митническо учреждение по COL. За допълнителните секции отворете експертния XML редактор със справочник на полетата. Запишете черновата с **Запази чернова**.
3. Подайте идентификатора на оператора за LRN. **Провери локално** прилага официалната XSD схема и реализираните национални проверки. **Провери декларацията и всички позиции** изпълнява и жива ТАРИК проверка. Можете да проверите и отделна позиция.
4. Експортирайте BG415A.xml и подгответе PDF документите от чеклиста. В МИСВ използвайте „Зареждане от файл“. Подаването и подписването с КЕП са в портала.
5. Пуснете получения XML в декодера. BG906A съдържа грешките и указатели към полета. BG426A означава **регистрация**, BG428A — **приемане**, BG429A — **вдигане**, BG460A — **контрол**. Корекцията с нов LRN създава отделна чернова.

## Обхват на първия срез

Вграденият пакет е МИСВ **5.09**. Генераторът извлича 44 XSD файла, 357 описания на полета за BG415A и 241 определения на правила за всички съобщения. Валидаторът изпълнява пълната XSD за експортирания XML и подмножество H1 бизнес проверки. Останалите определения са справочни. Проверки в регистри, например за активна EORI регистрация, се извършват от компетентната система. Успешна локална проверка не гарантира приемане от МИСВ.

ТАРИК връща отделни суми по вид налог и валута, блокиращи грешки и предупреждения. Калкулаторът работи по стокова позиция. Времето зависи от външната услуга. Експортът запазва подаден идентификатор на вече прикачен документ. За нов PDF се използва документираната операция в портала. [Източници и проверени технически детайли](docs/sources.md)

## Локални данни и стартиране

Десктоп версията отваря собствен нативен прозорец. Не са нужни Go, Node, Python или локален сървър. Windows използва системния Edge WebView2, macOS използва WKWebView, а Linux — GTK 3 и WebKitGTK 4.1. Програмата няма телеметрия. Единствено изрично стартирана онлайн проверка изпраща тарифа, дата, произход, режим, стойност, мерни единици, корекции и кодове на документи към официалния български калкулатор. EORI, LRN, адреси, номера и съдържание на документи остават на компютъра.

За **Linux x86-64** изберете един от двата формата:

- **AppImage** — запазете `OpenEUCustoms-linux-amd64.AppImage`, разрешете изпълнението му в свойствата на файла и го отворете с двоен клик. Използва системните GTK 3 и WebKitGTK 4.1. При недостъпен FUSE стартирайте с `./OpenEUCustoms-linux-amd64.AppImage --appimage-extract-and-run`. Външните папки `themes/` и `locales/` могат да стоят до AppImage файла.
- **Debian/Ubuntu** — от папката с файла изпълнете `sudo apt install ./OpenEUCustoms-linux-amd64.deb`. APT проверява зависимостите и инсталира нужните библиотеки, когато са налични за вашата версия. След това отворете **OpenEUCustoms** от менюто с приложения.

Черновите, профилите и броячите за LRN се пазят в `OpenEUCustoms/workspace.db` в потребителската конфигурационна директория. `OPENEU_CUSTOMS_DATA` избира друга директория. Броячът е локален за оператора и годината. При работа на няколко машини координирайте номерацията. Използвайте изцяло синтетични данни във всички примери, шаблони, тестове и доклади за грешки.

Основният език е български. Изберете английски и тема от **Настройки**. Добавяйте JSON файлове в `locales/` и CSS файлове в `themes/` до изпълнимия файл. Инструкциите за компилация, CLI и обновяване на спецификациите са по-долу.

## English

OpenEUCustoms is an open-source desktop workspace for preparing EU customs declarations. **Bulgaria — MISV H1 imports** is the actively maintained adapter. The EU core is based on UCC Annex B. H7 is a planned dataset with its own national schema package. Community adapters can add countries, exports, transit and other procedures.

Choose a commercial import (40 00), transfer of residence (40 00 + C01), blank H1, saved draft or an existing BG415A. Use the guided editor for parties, local profiles, documents and goods items. Expert mode retains the complete national XML and has a searchable field reference. Save the draft, validate it, optionally request a tariff assessment, then export XML and follow the PDF checklist. Open the response in the decoder and use the LRN to find the declaration for correction.

The first slice embeds MISV 5.09, original schemas and official reference data. XSD validation covers the full exported message. The executable H1 rule set covers a subset of the 241 definitions in the multi-message workbook. The catalog also contains rules requiring external registries or operational context. No production submission, signature or acceptance has been tested. The published calculator returns levy amounts, errors and warnings. Its public interface gives no latency guarantee or proof of equivalence to every asynchronous MISV check. [Source notes](docs/sources.md)

### Run and build

A release tag `v*` runs native packaging on GitHub Actions. Windows gets an executable, macOS a zipped universal app bundle and Linux x86-64 an AppImage, a Debian package and the native executable. A separate headless CLI is provided for each platform. Start the desktop executable directly. The OS supplies WebView2 on Windows, WKWebView on macOS, or GTK 3 and WebKitGTK 4.1 on Linux. On Linux, grant execute permission to the downloaded binary if needed. No development runtime is required on an end-user machine.

For the portable AppImage, allow execution in the file properties and double-click it. It uses system GTK 3 and WebKitGTK 4.1. If FUSE is unavailable, run `./OpenEUCustoms-linux-amd64.AppImage --appimage-extract-and-run`. Place optional `themes/` and `locales/` beside the AppImage. On Debian or Ubuntu, `sudo apt install ./OpenEUCustoms-linux-amd64.deb` resolves dependencies and installs the launcher in the applications menu.

For development, use Go 1.27, Node 24, npm and Wails 2.17.1. On Ubuntu 24.04 install `build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev`. Builds embed React, fonts, translations, themes and schemas in the executable.

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
export PATH="$(go env GOPATH)/bin:$PATH"
wails build -tags webkit2_41          # Linux
# wails build -webview2 error         # Windows
# wails build -platform darwin/universal   # macOS
go build -trimpath -o build/bin/openeucustoms ./cmd/cli
go test ./...
```

After the Linux desktop build, run `tools/package-linux` on an amd64 Debian or Ubuntu host with `dpkg-dev`, `squashfs-tools`, `curl` and Python 3. Both packages are written to `build/bin/`. The script downloads the pinned AppImage runtime and verifies its SHA-256. For offline packaging, point `APPIMAGE_RUNTIME_FILE` at a local copy of that runtime.

Wails generates the TypeScript bindings before running npm. To build just the frontend, run `wails generate module` (add `-tags webkit2_41` for Linux), then `npm --prefix web ci` and `npm --prefix web run build`. Run the editor and workspace regression tests with `npm --prefix web test`.

### Headless example

The example traders, office in the declaration, document references and identifiers are fictitious. Reference catalogs contain genuine public administrative codes and office names. Run from the repository root.

```sh
go run ./cmd/cli template commercial
go run ./cmd/cli generate examples/commercial.json > BG415A.xml
go run ./cmd/cli validate BG415A.xml
go run ./cmd/cli decode examples/BG906A.xml
go run ./cmd/cli taric-check examples/tariff.json
```

Pass a numeric operator identifier as a third argument to `generate` to reserve a fresh LRN. Validation and blocking tariff findings return a nonzero exit code. Drafts, profiles and LRN counters stay in a private local bbolt database under the OS user configuration directory. Override its location with `OPENEU_CUSTOMS_DATA`. Keep that database when moving work between machines. Use synthetic data for every example or test fixture.

### Refresh the Bulgarian adapter

The source archives and manual can be downloaded from the Customs Agency e-Portal. The importer takes an archive or extracted directory, the EU COL ZIP and official code-list workbooks. Python, openpyxl and 7-Zip are developer tools used during regeneration. The desktop executable uses embedded data offline.

```sh
mkdir -p .research
curl -fL 'https://ep.customs.bg/eportal/common/downloadFile?fileId=703' -o .research/MISV-5.09.7z
curl -fL 'https://ec.europa.eu/taxation_customs/dds2/rd/compressed_file/data_download/COL-Generic-20261201.zip' -o .research/COL-Generic-20261201.zip
tools/fetch-misv-codes .research/codes
tools/sync-misv-spec .research/MISV-5.09.7z .research/COL-Generic-20261201.zip --codes .research/codes
go test ./...
```

For a new version, use the currently published URLs and filenames. Review changed rules and field links before updating their executable predicates. The generator keeps the workbook's illustrative lists separate from the published nomenclatures. Raw manuals and archives stay outside version control.

[Architecture and extension guide](docs/architecture.md) · [Official sources and attachment workflow](docs/sources.md) · [GNU AGPLv3](LICENSE)
