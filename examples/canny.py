import cv2
import numpy as np
import base64

def handler(params, context):
    # Parameters: @target_res and the image in base64 @b64_img
    target_res = int(params.get("resolution", 500))
    b64_img = params.get("image_b64", None)

    if b64_img:
        img_bytes = base64.b64decode(b64_img)
        nparr = np.frombuffer(img_bytes, np.uint8)
        base_img = cv2.imdecode(nparr, cv2.IMREAD_COLOR)
    else:
        rng = np.random.default_rng(42)
        base_img = rng.integers(0, 256, (128, 128, 3), dtype=np.uint8)

    # Resize to target resolution
    img = cv2.resize(base_img, (target_res, target_res), interpolation=cv2.INTER_CUBIC)

    # Noise reduction
    denoised = cv2.fastNlMeansDenoisingColored(img, None, 10, 10, 7, 21)
    edges = cv2.Canny(denoised, 100, 200)

    return {
        "resolution": f"{target_res}x{target_res}",
        "edge_pixels": int(np.count_nonzero(edges))
    }