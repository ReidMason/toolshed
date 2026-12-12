export function burstSegments<T extends { burst: number }>(photos: T[]): { burst: number; photos: T[] }[] {
  const segments: { burst: number; photos: T[] }[] = [];
  for (const photo of photos) {
    const last = segments.at(-1);
    if (last && last.burst === photo.burst) last.photos.push(photo);
    else segments.push({ burst: photo.burst, photos: [photo] });
  }
  return segments;
}
