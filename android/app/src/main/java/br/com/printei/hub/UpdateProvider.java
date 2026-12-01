package br.com.printei.hub;
import android.content.*;import android.database.Cursor;import android.database.MatrixCursor;import android.net.Uri;import android.os.ParcelFileDescriptor;import android.provider.OpenableColumns;import java.io.*;
public class UpdateProvider extends ContentProvider {
 public boolean onCreate(){return true;}
 public String getType(Uri u){file(u);return "/update.apk".equals(u.getPath())?"application/vnd.android.package-archive":"application/pdf";}
 private File file(Uri u){if("/update.apk".equals(u.getPath()))return new File(getContext().getCacheDir(),"update.apk");String p=u.getPath();if(p!=null&&p.matches("/quotes/quote-[0-9]+[.]pdf"))return new File(new File(getContext().getCacheDir(),"quotes"),u.getLastPathSegment());throw new SecurityException("Invalid file");}
 public ParcelFileDescriptor openFile(Uri u,String mode)throws FileNotFoundException{if(!"r".equals(mode))throw new SecurityException();return ParcelFileDescriptor.open(file(u),ParcelFileDescriptor.MODE_READ_ONLY);}
 public Cursor query(Uri u,String[] p,String s,String[] a,String sort){File f=file(u);String name="/update.apk".equals(u.getPath())?"Printei-Hub.apk":u.getQueryParameter("name");if(name==null)name="Orcamento.pdf";String[] cols=p==null?new String[]{OpenableColumns.DISPLAY_NAME,OpenableColumns.SIZE}:p;MatrixCursor c=new MatrixCursor(cols);Object[] row=new Object[cols.length];for(int i=0;i<cols.length;i++){if(OpenableColumns.DISPLAY_NAME.equals(cols[i]))row[i]=name;else if(OpenableColumns.SIZE.equals(cols[i]))row[i]=f.length();}c.addRow(row);return c;}
 public Uri insert(Uri u,ContentValues v){throw new UnsupportedOperationException();}public int delete(Uri u,String s,String[] a){throw new UnsupportedOperationException();}public int update(Uri u,ContentValues v,String s,String[] a){throw new UnsupportedOperationException();}
}
