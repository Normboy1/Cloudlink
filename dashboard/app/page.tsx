'use client';

import React, { useState } from "react";

export default function Home(){
  const [file, setFile] = useState<File|null>(null);
  const [host, setHost] = useState("");
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<string>("");
  const API = process.env.NEXT_PUBLIC_API || "http://localhost:8080";

  async function pushFile(e: React.FormEvent){
    e.preventDefault();
    if(!file || !host) return alert("pick file and host pubkey");
    
    setLoading(true);
    setResult("");
    
    try {
      const b = await file.arrayBuffer();
      const bytes = new Uint8Array(b);
      const base64 = Buffer.from(bytes).toString('base64');
      
      // compute sha256
      const hashBuffer = await crypto.subtle.digest('SHA-256', bytes);
      const hashArray = Array.from(new Uint8Array(hashBuffer));
      const hashHex = hashArray.map(b=>b.toString(16).padStart(2,'0')).join('');

      const chunkId = crypto.randomUUID();
      const payload = { 
        host_pubkey: host, 
        chunk_id: chunkId, 
        bytes_b64: base64, 
        hash: hashHex, 
        owner_id: "test-user" 
      };
      
      const r = await fetch(`${API}/push_chunk_direct`, { 
        method: 'POST', 
        headers: {'Content-Type':'application/json'}, 
        body: JSON.stringify(payload) 
      });
      
      const j = await r.json();
      setResult(`✅ Success!\nChunk ID: ${chunkId}\nResponse: ${JSON.stringify(j, null, 2)}`);
    } catch (error) {
      setResult(`❌ Error: ${error}`);
    } finally {
      setLoading(false);
    }
  }

  async function loadHosts() {
    try {
      const r = await fetch(`${API}/hosts`);
      const hosts = await r.json();
      if (hosts.length > 0) {
        setHost(hosts[0].pubkey);
        setResult(`📡 Found ${hosts.length} host(s)\nUsing: ${hosts[0].pubkey}`);
      } else {
        setResult("⚠️ No hosts available");
      }
    } catch (error) {
      setResult(`❌ Error loading hosts: ${error}`);
    }
  }

  return (
    <main style={{padding: 40, fontFamily: 'system-ui'}}>
      <h1 style={{marginBottom: 30}}>🌐 CloudNode Dashboard</h1>
      
      <div style={{marginBottom: 20}}>
        <button onClick={loadHosts} style={{padding: '10px 20px', marginRight: 10}}>
          📡 Load Available Hosts
        </button>
      </div>
      
      <form onSubmit={pushFile} style={{marginBottom: 30}}>
        <div style={{marginBottom: 15}}>
          <label style={{display: 'block', marginBottom: 5}}>📁 File:</label>
          <input 
            type="file" 
            onChange={(e)=>setFile(e.target.files?e.target.files[0]:null)}
            style={{padding: 8, width: 400}}
          />
        </div>
        
        <div style={{marginBottom: 15}}>
          <label style={{display: 'block', marginBottom: 5}}>🔑 Host pubkey:</label>
          <input 
            value={host} 
            onChange={e=>setHost(e.target.value)} 
            style={{padding: 8, width: 600, fontFamily: 'monospace', fontSize: 12}}
            placeholder="Click 'Load Available Hosts' to auto-fill"
          />
        </div>
        
        <div>
          <button 
            type="submit" 
            disabled={loading || !file || !host}
            style={{
              padding: '12px 24px', 
              backgroundColor: loading ? '#ccc' : '#007bff',
              color: 'white',
              border: 'none',
              borderRadius: 4,
              cursor: loading ? 'not-allowed' : 'pointer'
            }}
          >
            {loading ? '⏳ Uploading...' : '🚀 Push File'}
          </button>
        </div>
      </form>
      
      {result && (
        <div style={{
          backgroundColor: '#f8f9fa',
          border: '1px solid #dee2e6',
          borderRadius: 4,
          padding: 15,
          whiteSpace: 'pre-wrap',
          fontFamily: 'monospace',
          fontSize: 14
        }}>
          {result}
        </div>
      )}
      
      <hr style={{margin: '30px 0'}} />
      
      <div style={{fontSize: 14, color: '#666'}}>
        <p><strong>Instructions:</strong></p>
        <ol>
          <li>Click "Load Available Hosts" to find connected agents</li>
          <li>Select a file to upload</li>
          <li>Click "Push File" to store it on the selected host</li>
        </ol>
        <p><strong>API Endpoint:</strong> {API}</p>
      </div>
    </main>
  );
}
