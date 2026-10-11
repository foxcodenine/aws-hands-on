# Lesson 4: the health check passes only on HTTP 200.
@app.route('/health')
def health_check():
    return jsonify({"status": "healthy"}), 200
