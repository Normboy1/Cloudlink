# Deploy CloudLink Dashboard to Vercel

## 🚀 Quick Deploy

### Option 1: Vercel CLI (Recommended)

1. **Install Vercel CLI:**
```bash
npm install -g vercel
```

2. **Login to Vercel:**
```bash
vercel login
```

3. **Deploy from dashboard directory:**
```bash
cd /Users/normanmaxey/CascadeProjects/CC/cloudlink-mini/dashboard
vercel
```

4. **Follow prompts:**
- Set up and deploy? **Y**
- Which scope? (Select your account)
- Link to existing project? **N**
- Project name? **cloudlink-mini** (or your choice)
- Directory? **./** (current directory)
- Override settings? **N**

5. **Deploy to production:**
```bash
vercel --prod
```

---

### Option 2: Vercel Web UI

1. **Go to:** https://vercel.com/new

2. **Import Git Repository:**
   - Connect your GitHub/GitLab account
   - Import the cloudlink-mini repository
   - Select `dashboard` as the root directory

3. **Configure Project:**
   - Framework Preset: **Vite**
   - Build Command: `npm run build`
   - Output Directory: `dist`
   - Install Command: `npm install`

4. **Environment Variables:**
   - Add: `VITE_API_URL` = `https://624gtaw1uh.execute-api.us-east-1.amazonaws.com/prod`

5. **Click Deploy!**

---

### Option 3: Deploy from Local Build

1. **Build locally:**
```bash
cd dashboard
npm install
npm run build
```

2. **Deploy dist folder:**
```bash
vercel --prod dist/
```

---

## ✅ After Deployment

Your dashboard will be live at:
```
https://cloudlink-mini-[random].vercel.app
```

Or custom domain:
```
https://your-domain.com
```

---

## 🔧 Configuration

The dashboard is configured to use:
- **API URL:** `https://624gtaw1uh.execute-api.us-east-1.amazonaws.com/prod`
- **Framework:** Vite + React + TypeScript
- **Styling:** TailwindCSS

---

## 🌐 Enable CORS on API

If you get CORS errors, update your Lambda functions to allow Vercel domain:

```python
def cors_headers():
    return {
        'Access-Control-Allow-Origin': 'https://your-app.vercel.app',
        'Access-Control-Allow-Headers': 'Content-Type',
        'Access-Control-Allow-Methods': 'GET,POST,OPTIONS'
    }
```

Or allow all (for testing):
```python
'Access-Control-Allow-Origin': '*'
```

---

## 📊 Features

Once deployed, your dashboard will show:
- ✅ Real-time node monitoring
- ✅ Task submission interface
- ✅ Mesh topology visualization
- ✅ Task history and status
- ✅ System metrics

---

## 🎉 You're Done!

Share the URL with anyone - they can:
- View all nodes
- Submit tasks
- Monitor the mesh network
- See real-time updates

**No authentication needed** (add later if desired)
