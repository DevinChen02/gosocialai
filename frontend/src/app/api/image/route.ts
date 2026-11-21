import { handleImageRequest } from "@/lib/server/image-handler";

export const maxDuration = 240;

export async function POST(request: Request) {
  return handleImageRequest(request);
}
// frontend route will send request to openai, can also put this in backend go files to do the same thing
