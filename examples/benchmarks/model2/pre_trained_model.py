import tensorflow as tf
import os


def handler(params, context):
    base_dir = os.path.dirname(os.path.abspath(__file__))
    weights_path = os.path.join(base_dir, "my.weights.h5")

    batch_size = int(params.get("batch_size", 1))
    iterations = int(params.get("iterations", 1))

    model = tf.keras.applications.MobileNetV2(
        weights=None,
        include_top=False,
        alpha=0.35,
        input_shape=(224, 224, 3),
    )
    model.load_weights(weights_path)

    @tf.function
    def run_step(x):
        return model(x, training=False)

    x = tf.random.normal([batch_size, 224, 224, 3])
    _ = run_step(x)

    last_out = None
    for _ in range(iterations):
        x = tf.random.normal([batch_size, 224, 224, 3])
        last_out = run_step(x)

    return {
        "batch_size": batch_size,
        "iterations": iterations,
        "output_shape": list(last_out.shape),
    }