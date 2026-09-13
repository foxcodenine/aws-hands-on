// AWS SDK classes used to communicate with Amazon S3.

// S3Client           -> creates the connection/client used to send commands to S3.
// GetObjectCommand   -> downloads a file from an S3 bucket.
// PutObjectCommand   -> uploads a file to an S3 bucket.
import { S3Client, GetObjectCommand, PutObjectCommand } from '@aws-sdk/client-s3';

// sharp — a third-party image-processing library, the Node equivalent of Python's Pillow in your other file. It's not built into Node; 
// it needs npm install sharp. It does the actual resize: sharp(content_buffer).resize(width).toBuffer().
import { Readable } from 'stream';

// stream — Node's built-in module for handling data that arrives in chunks rather than all at once. 
import sharp from 'sharp';

// util — another Node built-in, general-purpose helpers. Here it's just util.inspect(event, {depth: 5}), 
// used for logging — it prints nested objects fully, where a plain console.log() would cut them off after a couple of levels.
import util from 'util';

// -----------------------------------------------------------------------------

// create S3 client
const s3 = new S3Client({ region: 'eu-west-1' });

// define the handler function
async function handler (event, context) {

    // Log the Lambda event and get the source bucket
    console.log(
        "Reading options from event:\n",
        util.inspect(event, { depth: 5 })
    );

    const srcBucket = event.Records[0].s3.bucket.name;

    // Decode the S3 object key
    const srcKey = decodeURIComponent(
        event.Records[0].s3.object.key.replace(/\+/g, " ")
    );

    const dstBucket = srcBucket + "-resized";
    const dstKey = "resized-" + srcKey;

    // Get the image file extension
    const typeMatch = srcKey.match(/\.([^.]*)$/);

    if (!typeMatch) {
        console.log("Could not determine the image type.");
        return;
    }

    // Only allow JPG and PNG images
    const imageType = typeMatch[1].toLowerCase();

    if (imageType !== "jpg" && imageType !== "png") {
        console.log(`Unsupported image type: ${imageType}`);
        return;
    }

    try {

        // Download the original image from S3
        const params = {
            Bucket: srcBucket,
            Key: srcKey
        };

        const response = await s3.send(
            new GetObjectCommand(params)
        );

        const stream = response.Body;

        // Check that S3 returned a readable stream
        if (!(stream instanceof Readable)) {
            throw new Error("Unknown object stream type");
        }

        // Convert the stream into a buffer
        const contentBuffer = Buffer.concat(
            await stream.toArray()
        );

        // Resize the image to 200px wide
        const width = 200;

        const outputBuffer = await sharp(contentBuffer)
            .resize(width)
            .toBuffer();

        // Upload the resized image to the destination bucket
        const destParams = {
            Bucket: dstBucket,
            Key: dstKey,
            Body: outputBuffer,
            ContentType: "image"
        };

        await s3.send(
            new PutObjectCommand(destParams)
        );

        console.log(
            "Successfully resized " +
            srcBucket + "/" + srcKey +
            " and uploaded to " +
            dstBucket + "/" + dstKey
        );

    } catch (error) {
        console.log(error);
        return;
    }
};


export {
    handler,
}

// zip -r function.zip .