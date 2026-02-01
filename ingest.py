import os
import time
from pinecone import Pinecone, ServerlessSpec
import google.generativeai as genai
from dotenv import load_dotenv

# 1. Load Secrets
load_dotenv()
PINECONE_KEY = os.getenv("PINECONE_API_KEY")
GOOGLE_KEY = os.getenv("GOOGLE_API_KEY")

if not PINECONE_KEY or not GOOGLE_KEY:
    raise ValueError("Missing API Keys! Did you create the .env file?")

# 2. Setup Clients
pc = Pinecone(api_key=PINECONE_KEY)
genai.configure(api_key=GOOGLE_KEY)
INDEX_NAME = "resume-index"

# 3. Create Index (if it doesn't exist)
existing_indexes = [i.name for i in pc.list_indexes()]
if INDEX_NAME not in existing_indexes:
    print(f"Creating index: {INDEX_NAME}...")
    pc.create_index(
        name=INDEX_NAME,
        dimension=768, # Must match the embedding model
        metric="cosine",
        spec=ServerlessSpec(cloud="aws", region="us-east-1")
    )
    time.sleep(10) # Wait for it to spin up

index = pc.Index(INDEX_NAME)

# 4. Your "Data" (The Resume)
resume_text = """
Nicholas Karlson
Email: nick@rcoding.org | Location: Victoria, BC
Summary: Experienced IT professional and Statistician (MS) with a focus on building high-performance SaaS applications using Python and Go.
Skills: Python, Go (Golang), Docker, Kubernetes, Google Cloud Platform (GCP), SQL, Statistics, R.
Experience:
- Founder, LedgerLoom: Built a double-entry accounting SaaS using Go for ingestion and Python for forecasting.
- Open Source: Maintainer of PyStatsV1, ensuring reproducible research in statistics.
Education:
- Master of Science in Statistics.
"""

# 5. Embed and Upload
print("Generating vectors...")
# Use Gemini's embedding model
result = genai.embed_content(
    model="models/text-embedding-004",
    content=resume_text,
    task_type="retrieval_document"
)

print("Uploading to Pinecone...")
index.upsert(
    vectors=[
        {
            "id": "resume_chunk_1",
            "values": result['embedding'],
            "metadata": {"text": resume_text}
        }
    ]
)

print("Success! Your resume is now in the Vector Database.")
