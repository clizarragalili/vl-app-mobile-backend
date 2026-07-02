ALTER TABLE package_images
    ADD COLUMN IF NOT EXISTS object_key TEXT;
