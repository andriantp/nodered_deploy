// node-red-settings.js
module.exports = {
  // en/disable projects jika perlu
  // Timezone & locale
  editorTheme: {
    projects: {
      enabled: true
    }
  },

  // Secret untuk enkripsi credential node
  credentialSecret: "random-secret-key",

  // konfigurasi admin auth (satu user contoh)
  // Setting login 
  adminAuth: {
    type: "credentials",
    users: [
      {
        username: "admin",
        // masukkan hash (bcrypt) di sini, bukan password biasa
        password: "$2a$14$9W/T23lKE9/AcrXv4lMvXOHmTYFmaaZj5Lou2rinPlgSNpibZFcQa",
        permissions: "*"
      }
    ]
  },

  // (opsional) mau pakai httpNodeAuth untuk melindungi http nodes juga:
  // httpNodeAuth: {user:"apiuser",pass:"$2b$...hashed..."}

  // sisanya biarkan default dari image
};
