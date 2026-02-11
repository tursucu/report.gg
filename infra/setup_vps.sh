#!/bin/bash

# 1. Update & Install Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sh get-docker.sh

# 2. Create Deploy User
useradd -m -s /bin/bash deploy
usermod -aG docker deploy

# 3. Generate SSH Key for GitHub Actions
mkdir -p /home/deploy/.ssh
ssh-keygen -t ed25519 -N "" -f /home/deploy/.ssh/id_ed25519
cat /home/deploy/.ssh/id_ed25519.pub >> /home/deploy/.ssh/authorized_keys
chown -R deploy:deploy /home/deploy/.ssh
chmod 700 /home/deploy/.ssh
chmod 600 /home/deploy/.ssh/authorized_keys

# 4. Display Info for GitHub Secrets
echo ""
echo "==================================================="
echo "✅ VPS SETUP COMPLETE!"
echo "==================================================="
echo "Add these to GitHub Secrets (Settings > Secrets > Actions):"
echo ""
echo "VPS_HOST:      (Your Server IP)"
echo "VPS_USER:      deploy"
echo "VPS_SSH_KEY:   (Copy the private key below)"
echo "---------------------------------------------------"
cat /home/deploy/.ssh/id_ed25519
echo "---------------------------------------------------"
