using System;
using System.Linq;
using System.Net.Sockets;
using System.Text;
using System.Net;
using GaiaNet.GaiaNets;
using GaiaNet.BasicNet;
using System.Threading;
using GaiaNet.Encrypt;

namespace GaiaNet.Relay
{
  public class TcpRelay
  {
    private Socket inSocket;
    private TcpClient outSocket;
    private byte[] upByts = new byte[1024*3000];
    private byte[] downByts = new byte[1024*3000];
    private int upBytsNum, downBytsNum, closeSockNum=0;
    private Boolean upStreamOpen = true;
    private Boolean downStreamOpen = true;

    private Boolean isStartPoint = false;
    private Boolean isEndPoint = false;
    private Boolean isPrint = false;
    private RelayHeader relayHeader = null;
    private SimpleCipher encryptor = null;

    private static readonly log4net.ILog log = log4net.LogManager.GetLogger(
      System.Reflection.MethodBase.GetCurrentMethod().ReflectedType);

    public TcpRelay(Socket inSocket){
      this.inSocket = inSocket;
    }
    public TcpRelay(byte[] header, Socket inSocket){
      if (header==null || inSocket==null) return;
      this.isStartPoint = true;
      this.relayHeader = new RelayHeader().FromBytes(header);
      this.inSocket = inSocket;
      ConstructEncryptor();
    }

    private byte[] InByts(){
        byte[] byts = upByts.Take(upBytsNum).ToArray();
        if (isStartPoint && this.encryptor!=null) {
            encryptor.Encode(byts);
        }
        if (isEndPoint && this.encryptor!=null) {
          encryptor.Decode(byts);
        }
        return byts;
    }
    private byte[] OutByts(){
      return downByts.Take(downBytsNum).ToArray();
    }

    public void Relay(){
      try {
        log.Info("Receive Relay request from: " + inSocket.RemoteEndPoint);
        if (!isStartPoint){ this.relayHeader = new RelayHeader().FromSocket(inSocket); }
        
        
        IPEndPoint relayDest = GetRelayDest(this.relayHeader);
        if (relayDest == null) { log.Info("Failed to get ip.");inSocket.Close();return; }
        outSocket = new TcpClient();
        AsyncRelay(relayDest);

      } catch (Exception e) { log.Info(e); }
    }

    private void ConstructEncryptor() { //Encryptor only constructed in the start and end point.
        if (this.relayHeader.Encrypt == EncryptType.SimpleCipher) {
            this.encryptor = new SimpleCipher(Config.password);
        }
    }


    // Based on event, Every TcpRelay has inSocket and outSocket to upstream / downstream
    private void AsyncRelay(IPEndPoint iPEndPoint){
      outSocket.BeginConnect(iPEndPoint.Address, iPEndPoint.Port, asyncRes=>{
        try{
          outSocket.EndConnect(asyncRes);
          if (!isEndPoint){    // NOT EndPoint, continue to relay
            byte[] headers = (new byte[] {(byte)NetType.Relay}).Concat(this.relayHeader.ToBytes()).ToArray();
            outSocket.Client.Send(headers);
          } else {      // is EndPoint, have read some informations in socket to find dest.
            if (iPEndPoint.Port == 443){  //https
              inSocket.Send(Encoding.ASCII.GetBytes("HTTP/1.1 200 Connection Established\r\n\r\n"));
            } else{   // http and others.
              outSocket.Client.Send(InByts()); 
            }
          }
          new Thread( UpStream ).Start();
          new Thread( DownStream ).Start();
        } catch (System.Exception) { StopRelay("AsyncRelay"); CloseSocket(); }
      }, null);
    }

    private void UpStream() {
        try {while (true) {
            upBytsNum = inSocket.Receive(upByts, 0, upByts.Length, SocketFlags.None);
            if (upBytsNum == 0 || !upStreamOpen || !downStreamOpen) {// Close the Relay.
                if (upBytsNum == 0) { 
                    log.Info(String.Format("Channel Id={0}, FromSocket closed and get 0 data", this.relayHeader.Id)); 
                }
                StopRelay();
                CloseSocket();
                return;
            }

            if (isPrint) {
                System.Console.WriteLine("====================UpStream===============================");
                System.Console.WriteLine("Channel Id:" + this.relayHeader.Id);
                System.Console.WriteLine(Encoding.ASCII.GetString(InByts()));
            }

            outSocket.Client.Send(InByts(), 0, InByts().Length, SocketFlags.None);

        }
        } catch (System.Exception) {
            log.Error("inSocket receive and outSocket send failed ");
            StopRelay(); 
            CloseSocket(); 
        }
    }

    // outSocket --> DownStream --> inSocket
    private void DownStream() {
        try { while(true) {
            downBytsNum = outSocket.Client.Receive(downByts, 0, downByts.Length, SocketFlags.None);
            if (downBytsNum == 0 || !upStreamOpen || !downStreamOpen) {// Close the Relay.
                if (downBytsNum == 0) {
                    log.Info(String.Format("Channel Id={0}, ToSocket closed and get 0 data", this.relayHeader.Id)); 
                }
                StopRelay();
                CloseSocket();
                return;
            }

            if (isPrint) {
                System.Console.WriteLine("====================DownStream===============================");
                System.Console.WriteLine("Channel Id:" + this.relayHeader.Id);
                System.Console.WriteLine(Encoding.ASCII.GetString(OutByts()));  
            }
            inSocket.Send(OutByts(), 0, OutByts().Length, SocketFlags.None);
        }
        } catch (System.Exception) {
            log.Error("outSocket receive and inSocket send failed");
            StopRelay(); 
            CloseSocket(); 
        }
    }

    private void StopRelay(){StopRelay(" ");}
    private void StopRelay(string msg){
    //   System.Console.WriteLine("Channel Id={0} is Stoping with message: {1}", this.relayHeader.Id, msg);
      upStreamOpen = false;
      downStreamOpen = false;
    }
    private void CloseSocket(){
      closeSockNum += 1;
      if (closeSockNum > 1){ //Only work when this is called by both DownStream() and UpStream().
        inSocket.Close();
        outSocket.Close();
      }
    }


    private IPEndPoint GetIPFromHeader(EncryptType encryptType){
      try {
        upBytsNum = inSocket.Receive(upByts);
        string headers = Encoding.UTF8.GetString(upByts.Take(upBytsNum).ToArray());  //Maybe not the UTF8 code.
        if (headers.Contains("journals.aps.org")){ isPrint = true; }
        if (headers.Contains("arxiv.org")){ isPrint = true; }
        
        // find the host name from the headers.
        char[] delimiterChars = {' ', '\n'};
        string[] headersSplit = headers.Split(delimiterChars);
        string host = "";
        int port = 0;
        for (int i = 0; i < headersSplit.Length; i++){
          if (headersSplit[i].Contains("Host:")){
            string hostport = headersSplit[i+1];
            host = hostport.Split(":")[0].Trim();
            port = 80;
            if (hostport.Split(":").Length > 1){
                port = int.Parse( hostport.Split(":")[1].Trim() );
            }
            break;
          }
        };
        log.Info("Host: " + host  + ", port=" + port);

        // get ip from the hostname with the DNS query.
        IPAddress[] iPAddresses = Dns.GetHostAddresses(host);
        if (iPAddresses.Length == 0){
            log.Info("Can not resolve the ip from: " + host);
            return null;
        }
        IPEndPoint iPEndPoint = new IPEndPoint(iPAddresses[0], port);
        return iPEndPoint;
      } catch (Exception e) {log.Info(e); return null;}
    }

    private IPEndPoint GetRelayDest(RelayHeader relayHeader){
        IPEndPoint relayDest = null;
        if (relayHeader.Type == RelayType.IP){
            relayDest = new IPEndPoint(IPAddress.Parse(relayHeader.Name), Config.serverPort);
        } else if (relayHeader.Type == RelayType.Node) {
            relayDest = DHTLikeNet.GetNodeIP(relayHeader.Name);
        } else{
            log.Error(String.Format("The relayHeader.Type={0} is not defined.", relayHeader.Type));
            return null;
        }

        if (relayDest!=null && IPAddress.IsLoopback(relayDest.Address) && relayDest.Port==Config.serverPort) { 
            this.isEndPoint = true;
            ConstructEncryptor();
            relayDest = GetIPFromHeader(relayHeader.Encrypt); 
        }
        return relayDest;
    }
  }
}