# 🛒 Go E-Commerce Store

متجر إلكتروني متكامل مبني باستخدام Go Stack (Go + Gin + PostgreSQL + React + TypeScript)

## 🚀 المكدس التقني

### Backend
- **Go (Golang)** - لغة البرمجة الأساسية
- **Gin** - إطار عمل الويب
- **GORM** - ORM لقاعدة البيانات
- **PostgreSQL** - قاعدة البيانات
- **JWT** - المصادقة والتوثيق
- **bcrypt** - تشفير كلمات المرور

### Frontend
- **React.js** - مكتبة واجهة المستخدم
- **TypeScript** - للكتابة الآمنة
- **Tailwind CSS** - للتصميم
- **Axios** - للاتصال بالـ API

### DevOps
- **Docker** - للتحويل إلى حاويات
- **Docker Compose** - لإدارة الخدمات
- **PostgreSQL 15** - في حاوية Docker

## 📁 هيكل المشروع

```
go-ecommerce/
├── backend/          # تطبيق Go
│   ├── cmd/
│   │   └── api/      # نقطة دخول التطبيق
│   ├── internal/
│   │   ├── config/   # الإعدادات
│   │   ├── handlers/ # معالجات HTTP
│   │   ├── models/   # نماذج البيانات
│   │   ├── repository/ # طبقة الوصول للبيانات
│   │   ├── service/  # منطق الأعمال
│   │   ├── middleware/ # الوسطاء
│   │   └── utils/    # أدوات مساعدة
│   ├── migrations/   # هجرات قاعدة البيانات
│   └── docs/         # توثيق API
├── frontend/         # تطبيق React
│   ├── public/
│   └── src/
│       ├── components/ # مكونات React
│       ├── pages/      # صفحات التطبيق
│       ├── services/   # خدمات API
│       ├── stores/     # إدارة الحالة
│       ├── types/      # تعريفات TypeScript
│       └── utils/      # أدوات مساعدة
├── docker/           # ملفات Docker
│   ├── docker-compose.yml
│   ├── Dockerfile.backend
│   └── Dockerfile.frontend
└── docs/             # التوثيق العام

```

## 🛠️ البدء السريع

### المتطلبات الأساسية

- Go 1.21+
- Node.js 18+
- Docker & Docker Compose
- PostgreSQL 15 (عبر Docker)

### 1. استنساخ المشروع

```bash
git clone <repository-url>
cd go-ecommerce
```

### 2. إعداد البيئة

```bash
# نسخ ملف البيئة
cp backend/.env.example backend/.env

# تعديل المتغيرات حسب الحاجة
nano backend/.env
```

### 3. تشغيل قاعدة البيانات

```bash
# تشغيل PostgreSQL في Docker
make docker-up

# أو يدوياً:
cd docker && docker compose up -d postgres
```

### 4. إعداد Backend

```bash
# تحميل المكتبات
cd backend
go mod download

# تشغيل التطبيق
go run cmd/api/main.go

# أو استخدام Makefile:
make backend-run
```

### 5. إعداد Frontend (سيتم لاحقاً)

```bash
cd frontend
npm install
npm start
```

## 📝 الأوامر المتاحة (Makefile)

```bash
make help              # عرض جميع الأوامر المتاحة
make setup             # إعداد البيئة الكاملة
make docker-up         # تشغيل PostgreSQL
make docker-down       # إيقاف جميع الخدمات
make docker-logs       # عرض سجلات Docker
make docker-clean      # حذف جميع البيانات
make backend-run       # تشغيل Backend
make backend-test      # اختبار Backend
make backend-build     # بناء Backend
make start             # تشغيل المشروع الكامل
make clean             # تنظيف المشروع
```

## 🔧 الإعدادات

### Backend (.env)

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=ecommerce_user
DB_PASSWORD=ecommerce_pass
DB_NAME=ecommerce_db
DB_SSLMODE=disable

SERVER_PORT=8080
GIN_MODE=debug

JWT_SECRET=your-secret-key
JWT_EXPIRY=24h

ALLOWED_ORIGINS=http://localhost:3000
```

## 🗄️ قاعدة البيانات

### الاتصال بـ PostgreSQL

```bash
# الاتصال من خلال Docker
docker exec -it ecommerce_postgres psql -U ecommerce_user -d ecommerce_db

# أو من الجهاز المحلي
psql -h localhost -p 5432 -U ecommerce_user -d ecommerce_db
```

### فحص صحة قاعدة البيانات

```bash
# فحص حالة الحاوية
docker ps | grep postgres

# فحص السجلات
docker logs ecommerce_postgres
```

## 🏗️ مراحل التطوير

- [x] **المرحلة 1**: إعداد البيئة والتكوين ✅
- [ ] **المرحلة 2**: هيكل المشروع الاحترافي
- [ ] **المرحلة 3**: إعداد قاعدة البيانات
- [ ] **المرحلة 4**: واجهة المستخدم الأساسية
- [ ] **المرحلة 5**: نظام المنتجات
- [ ] **المرحلة 6**: سلة التسوق
- [ ] **المرحلة 7**: البحث والفلترة
- [ ] **المرحلة 8**: التحسينات والتفاعلية

## 🧪 الاختبار

```bash
# اختبار Backend
make backend-test

# أو يدوياً
cd backend && go test -v ./...
```

## 📚 التوثيق

- [مستندات API](./docs/api.md) - سيتم إضافتها لاحقاً
- [دليل التطوير](./docs/development.md) - سيتم إضافتها لاحقاً

## 🤝 المساهمة

نرحب بالمساهمات! يرجى اتباع الخطوات التالية:

1. Fork المشروع
2. إنشاء فرع جديد (`git checkout -b feature/AmazingFeature`)
3. Commit التغييرات (`git commit -m 'Add some AmazingFeature'`)
4. Push إلى الفرع (`git push origin feature/AmazingFeature`)
5. فتح Pull Request

## 📄 الترخيص

هذا المشروع مرخص تحت [MIT License](LICENSE)

## 👨‍💻 المطورون

مبني باستخدام بروتوكول "ترس الشفرة-1" 🚀

## 📞 الدعم

للأسئلة والدعم، يرجى فتح Issue في المستودع.

---

**ملاحظة**: هذا المشروع في مرحلة التطوير النشط. الميزات يتم إضافتها تدريجياً حسب الوحدات المخططة.
