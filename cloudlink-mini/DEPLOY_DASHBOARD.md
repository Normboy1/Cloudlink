# Deploy CloudLink Dashboard - Quick Guide

## 🚀 Option 1: Vercel (Recommended - Free & Fast)

### Step 1: Login to Vercel
```bash
cd /Users/normanmaxey/CascadeProjects/CC/cloudlink-mini/dashboard
vercel login
```

This will:
- Open your browser
- Ask you to login/signup (free account)
- Authenticate the CLI

### Step 2: Deploy
```bash
vercel --prod
```

Answer the prompts:
- Set up and deploy? **Y**
- Which scope? (Select your account)
- Link to existing project? **N**
- Project name? **cloudlink-mini** (or your choice)
- Directory? **./** 
- Override settings? **N**

**Done!** You'll get a public URL like:
```
https://cloudlink-mini.vercel.app
```

---

## 🚀 Option 2: Netlify (Alternative)

### Step 1: Install Netlify CLI
```bash
npm install -g netlify-cli
```

### Step 2: Login & Deploy
```bash
cd /Users/normanmaxey/CascadeProjects/CC/cloudlink-mini/dashboard
netlify login
netlify deploy --prod
```

**Done!** You'll get a URL like:
```
https://cloudlink-mini.netlify.app
```

---

## 🚀 Option 3: GitHub Pages (Free)

### Step 1: Update vite.config.ts
```typescript
export default defineConfig({
  plugins: [react()],
  base: '/cloudlink-mini/'  // Add this line
})
```

### Step 2: Build & Deploy
```bash
npm run build
npx gh-pages -d dist
```

**Done!** URL:
```
https://yourusername.github.io/cloudlink-mini
```

---

## 🚀 Option 4: AWS S3 + CloudFront (Already Have S3)

### Make S3 Bucket Public
```bash
BUCKET="cloudlink-storage-438465125625-prod"

# Allow public access
aws s3api put-public-access-block \
  --bucket $BUCKET \
  --public-access-block-configuration \
    "BlockPublicAcls=false,IgnorePublicAcls=false,BlockPublicPolicy=false,RestrictPublicBuckets=false"

# Add bucket policy
cat > /tmp/policy.json << 'POLICY'
{
  "Version": "2012-10-17",
  "Statement": [{
    "Sid": "PublicRead",
    "Effect": "Allow",
    "Principal": "*",
    "Action": "s3:GetObject",
    "Resource": "arn:aws:s3:::cloudlink-storage-438465125625-prod/dashboard/*"
  }]
}
POLICY

aws s3api put-bucket-policy --bucket $BUCKET --policy file:///tmp/policy.json

# Enable website hosting
aws s3 website s3://$BUCKET --index-document dashboard/index.html
```

**URL:**
```
http://cloudlink-storage-438465125625-prod.s3-website-us-east-1.amazonaws.com/dashboard/index.html
```

---

## ✅ Recommended: Vercel

**Why Vercel?**
- ✅ Free forever
- ✅ Automatic HTTPS
- ✅ Global CDN
- ✅ Auto-deploys from Git
- ✅ Custom domains
- ✅ 1-minute setup

**Just run:**
```bash
cd dashboard
vercel login
vercel --prod
```

**That's it!** 🚀
