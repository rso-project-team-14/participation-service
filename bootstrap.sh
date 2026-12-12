cd deployment/kind
chmod +x apply.sh
./apply.sh
cd ../..
chmod +x build-image.sh
./build-image.sh