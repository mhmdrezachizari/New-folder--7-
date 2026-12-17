# فروشگاه ساده

ثبت، نمایش، ویرایش و حذف محصول را انجام می‌دهد.
داده‌ها در PostgreSQL و در volume داکر ذخیره می‌شوند.
اتصال دیتابیس با GORM انجام می‌شود و جدول از روی مدل `Product` خودکار ساخته می‌شود.

## فایل‌ها

```text
main.go                  اجرای برنامه
 database/
   database.go           اتصال به دیتابیس
 products/
   products.go           مشخصات محصول و مسیرهای GET، POST، PUT و DELETE
```

## اجرا

```powershell
docker compose up -d --build
```

## ثبت محصول

درخواست `POST` به `http://localhost:8090/api/products` با بدنه JSON:

```json
{"name":"کیبورد","price":500000}
```

یا در PowerShell:

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8090/api/products -ContentType 'application/json' -Body '{"name":"Keyboard","price":500000}'
```

قیمت عدد صحیح نامنفی است. واحد قیمت را خودتان یکسان انتخاب کنید، مثلاً تومان.

## دیدن محصولات

این آدرس را در مرورگر باز کنید:

http://localhost:8090/api/products

خروجی یک فهرست JSON است. صفحه گرافیکی ندارد.

## ویرایش محصول

درخواست `PUT` به `http://localhost:8090/api/products/1` با بدنه JSON:

```json
{"name":"ماوس","price":300000}
```

عدد `1` شناسه محصول است. نام و قیمت جایگزین می‌شوند و موجودی حفظ می‌شود.

## حذف محصول

درخواست `DELETE` به `http://localhost:8090/api/products/1` محصول را حذف می‌کند.
اگر محصول وجود نداشته باشد، پاسخ `404` برمی‌گردد.
