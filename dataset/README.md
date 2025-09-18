# Dataset

This directory contains the source data and processing tools for Taiwan address conversion.

## Data Sources

All data is sourced from Taiwan Post Office official datasets:

### Primary Source
- **Official Website**: https://www.post.gov.tw/post/internet/Download/index.jsp?ID=220306

### Dataset Files

1. **County_h_10906.xml** - County and administrative division data
   ```bash
   wget https://www.post.gov.tw/post/download/County_h_10906.xml
   ```

2. **village.txt** - Village Chinese-English correspondence table
   ```bash
   curl -s https://www.post.gov.tw/post/download/%E6%9D%91%E9%87%8C%E6%96%87%E5%AD%97%E5%B7%B7%E4%B8%AD%E8%8B%B1%E5%B0%8D%E7%85%A7.TXT | iconv -f big5 -t utf-8 -c > village.txt
   ```

3. **road.txt** - Street and road name Chinese-English correspondence table
   ```bash
   curl -s https://www.post.gov.tw/post/download/%E4%B8%AD%E8%8B%B1%E6%96%87%E8%A1%97%E8%B7%AF%E5%90%8D%E7%A8%B1%E5%B0%8D%E7%85%A7%E6%AA%941130401.TXT | iconv -f big5 -t utf-8 -c > road.txt
   ```
