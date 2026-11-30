# SocksScout — คู่มือการติดตั้ง

[README](README.md) · [ภาษา](../../README.md#languages) · [English](../setup.md)

SocksScout คือพร็อกซี SOCKS5 ขนาดเล็กที่ทำงานในเครื่อง ค้นหาและทดสอบพร็อกซีสาธารณะแบบ SOCKS5 และ HTTP CONNECT แล้วสลับไปใช้เส้นทางสำรองที่ตรวจสอบแล้วเมื่อเส้นทางปัจจุบันล้มเหลว อิมเมจรองรับ Linux amd64 และ arm64 และใช้งานบน macOS และ Windows ผ่าน Docker ได้

## 1. ติดตั้ง Docker

เริ่ม Docker Desktop บน macOS หรือ Windows บน Linux ให้ติดตั้ง Docker Engine และปลั๊กอิน Compose ตรวจสอบว่า Docker กำลังทำงานและใช้ Compose ได้ อิมเมจเป็นสาธารณะ จึงไม่ต้องล็อกอินรีจิสทรีหรือบิลด์เอง [การติดตั้ง Docker](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. เริ่ม SocksScout

รันคำสั่งในเทอร์มินัลของคอมพิวเตอร์หรือเซิร์ฟเวอร์ที่จะรันพร็อกซี หากใช้ Windows PowerShell ให้ใช้ `curl.exe` แทน `curl` หรือดาวน์โหลดไฟล์ Compose จาก GitHub แล้วบันทึกเป็น `compose.yaml` ในโฟลเดอร์ว่าง [ไฟล์ Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

รอจนบันทึกแสดงบรรทัด `selected` พร้อมที่อยู่พร็อกซี การสแกนครั้งแรกอาจใช้เวลาประมาณหนึ่งนาที กด Ctrl+C เพื่อออกจากหน้าดูบันทึก คอนเทนเนอร์จะยังทำงานเบื้องหลัง

## 3. เชื่อมต่อ Firefox หรือ Telegram

เลือกชนิด SOCKS5 ใช้โฮสต์ `127.0.0.1` และพอร์ต `1080` เว้นชื่อผู้ใช้และรหัสผ่านว่างไว้

- **Firefox** — เปิดการตั้งค่าพร็อกซีและเลือกการตั้งค่าแบบกำหนดเอง ใส่ที่อยู่ในช่อง **SOCKS Host** เลือก **SOCKS v5** และเปิดตัวเลือกส่ง DNS ผ่าน SOCKS v5 [ความช่วยเหลือ Firefox](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — เปิด **Settings → Advanced → Connection Type** เพิ่มพร็อกซี SOCKS5 และเปิดใช้งาน สำหรับ Telegram บน macOS ให้ดูที่ **Settings → Data and Storage → Use Proxy** [ความช่วยเหลือ Telegram](https://core.telegram.org/proxy#adding-a-proxy)

## 4. เชื่อมต่อกับเซิร์ฟเวอร์ระยะไกล

ให้พอร์ตของเซิร์ฟเวอร์ผูกกับที่อยู่ loopback เปิดอุโมงค์ SSH บนเครื่องที่ใช้ Firefox หรือ Telegram โดยแทน `user@your-server` ด้วยชื่อผู้ใช้ SSH และที่อยู่เซิร์ฟเวอร์ เปิดเทอร์มินัลค้างไว้และใช้ค่าพร็อกซีในเครื่องตามขั้นตอนด้านบน

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

ผู้ให้บริการพร็อกซีสาธารณะอาจเห็นปลายทางและอ่านทราฟฟิกที่ไม่ได้เข้ารหัส SOCKS5 นี้ส่งต่อเฉพาะ TCP ให้จำกัดพอร์ตที่ไม่ต้องยืนยันตัวตนไว้ที่ที่อยู่ loopback

## 5. ทดสอบการเชื่อมต่อ

รันคำสั่งบนเครื่องที่ใช้แอปไคลเอนต์ การตอบกลับ HTTP 200 ยืนยันว่าคำขอ HTTPS ผ่าน SOCKS5 และ DNS ถูกส่งผ่านพร็อกซีด้วย

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. อัปเดต ปรับค่า หรือหยุด

สองคำสั่งแรกใช้ดึงอิมเมจใหม่และเริ่มบริการ รันคำสั่งสุดท้ายแยกต่างหากเพื่อหยุดและนำบริการ Compose ออก หากต้องการเปลี่ยนรอบการดึงรายการ ให้แก้ `REFRESH_INTERVAL` ใน Compose (ค่าเริ่มต้น `1h`) แล้วรัน `docker compose up -d` อีกครั้ง

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## การแก้ปัญหา

- **พอร์ตถูกใช้งานอยู่แล้ว** เปลี่ยนเฉพาะพอร์ตที่เผยแพร่ เช่น `127.0.0.1:1081:1080/tcp` ปรับพอร์ตในแอป คำสั่งทดสอบ หรือฝั่งเซิร์ฟเวอร์ของอุโมงค์ SSH ตามความเหมาะสม
- **ไม่พบพร็อกซีที่ตรวจสอบแล้ว** ดูบันทึกของคอนเทนเนอร์ โฮสต์ต้องเข้าถึงรายการสาธารณะและพร็อกซีที่ทดสอบได้ ลองใหม่เมื่อโปรแกรมเลือกเส้นทางที่ใช้งานได้แล้ว [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **เชื่อมต่อได้เฉพาะเบราว์เซอร์หรือ Telegram** ตรวจสอบชนิด SOCKS5 โฮสต์ และพอร์ตในแอป สำหรับ Firefox ให้ตรวจการตั้งค่า DNS ผ่านพร็อกซีด้วย การเชื่อมต่อที่เปิดอยู่อาจขาดเมื่อสลับเส้นทาง ฟีเจอร์ที่พึ่งพา UDP เช่นการโทรบางประเภทอาจต้องใช้เส้นทางอื่น

[README](README.md) · [ภาษา](../../README.md#languages)
