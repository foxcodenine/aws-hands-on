# Step 2: install the libraries into python/ and zip it, so python/ is at the root of the archive
pip install -r requirements.txt -t python/
zip -r product-utilities-layer.zip python/
