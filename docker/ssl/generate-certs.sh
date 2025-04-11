#!/bin/sh

CERT_DIR="/etc/nginx/ssl"
DOMAIN="boilerplate-api-go.test"

# Create directory if it doesn't exist
mkdir -p $CERT_DIR

# Check if certificates already exist
if [ ! -f "$CERT_DIR/$DOMAIN.crt" ] || [ ! -f "$CERT_DIR/$DOMAIN.key" ]; then
    echo "Generating self-signed SSL certificates for $DOMAIN..."

    # Generate private key
    openssl genrsa -out "$CERT_DIR/$DOMAIN.key" 2048

    # Generate CSR configuration file
    cat > "$CERT_DIR/$DOMAIN.conf" << EOF
[req]
default_bits = 2048
prompt = no
default_md = sha256
distinguished_name = dn
x509_extensions = v3_req

[dn]
C=ES
ST=State
L=City
O=Organization
OU=OrganizationUnit
CN=$DOMAIN

[v3_req]
subjectAltName = @alt_names

[alt_names]
DNS.1 = $DOMAIN
DNS.2 = www.$DOMAIN
DNS.3 = localhost
EOF

    # Generate self-signed certificate
    openssl req -new -x509 -nodes -key "$CERT_DIR/$DOMAIN.key" \
        -config "$CERT_DIR/$DOMAIN.conf" \
        -out "$CERT_DIR/$DOMAIN.crt" \
        -days 3650

    echo "SSL certificates generated successfully"
else
    echo "SSL certificates already exist, no need to regenerate"
fi

# Ensure correct permissions
chmod 644 "$CERT_DIR/$DOMAIN.crt"
chmod 600 "$CERT_DIR/$DOMAIN.key"

echo "SSL configuration completed"
