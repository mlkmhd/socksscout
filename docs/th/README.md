# SocksScout — ไทย

[ภาษา](../../README.md#languages) · [English](../../README.md)

SocksScout คือพร็อกซี SOCKS5 ขนาดเล็กที่ทำงานในเครื่อง ค้นหาและทดสอบพร็อกซีสาธารณะแบบ SOCKS5 และ HTTP CONNECT แล้วสลับไปใช้เส้นทางสำรองที่ตรวจสอบแล้วเมื่อเส้นทางปัจจุบันล้มเหลว อิมเมจรองรับ Linux amd64 และ arm64 และใช้งานบน macOS และ Windows ผ่าน Docker ได้

**[คู่มือการติดตั้ง](setup.md)** · [ไฟล์ Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

เลือกชนิด SOCKS5 ใช้โฮสต์ `127.0.0.1` และพอร์ต `1080` เว้นชื่อผู้ใช้และรหัสผ่านว่างไว้

## การเลือกเส้นทาง

เมื่อเริ่มทำงานและทุกชั่วโมงตามค่าเริ่มต้น SocksScout จะดึงรายการ Dahono และทดสอบสูงสุด 96 รายการต่อโปรโตคอล จากนั้นจัดอันดับเส้นทางที่ผ่านการตรวจสอบใบรับรอง HTTPS และการทดสอบ Telegram MTProto ตามเวลาตอบสนอง HTTPS โปรแกรมเก็บเส้นทางสูงสุดห้าเส้นและตรวจสอบทุกนาที หากการเชื่อมต่อ TCP ที่เปิดอยู่ขาด แอปต้องเชื่อมต่อใหม่เพื่อใช้เส้นทางสำรอง [Dahono](https://github.com/Dahono-com/free-proxy-list)

ผู้ให้บริการพร็อกซีสาธารณะอาจเห็นปลายทางและอ่านทราฟฟิกที่ไม่ได้เข้ารหัส SOCKS5 นี้ส่งต่อเฉพาะ TCP ให้จำกัดพอร์ตที่ไม่ต้องยืนยันตัวตนไว้ที่ที่อยู่ loopback

## การพัฒนาและเผยแพร่

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

ไฟล์ Compose เพิ่มเติมสำหรับการพัฒนาจะสร้างไบนารี Go แบบสแตติกและบรรจุพร้อมใบรับรอง CA ในอิมเมจ scratch GitHub Actions รันชุดทดสอบและเผยแพร่ `latest` จาก `main` รวมถึงแท็ก SHA สำหรับแต่ละบิลด์และแท็กเวอร์ชันจากแท็ก Git เช่น `v0.1.0`
